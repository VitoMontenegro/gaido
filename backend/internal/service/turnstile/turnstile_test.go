package turnstile

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVerifyDisabledWithoutSecret(t *testing.T) {
	if err := New(Options{}).Verify(context.Background(), "", ""); err != nil {
		t.Fatalf("disabled service must pass: %v", err)
	}
	var s *Service
	if s.Enabled() {
		t.Fatal("nil service must be disabled")
	}
}

func TestVerify(t *testing.T) {
	cases := []struct {
		name, token, body string
		status            int
		want              error
	}{
		{"success", "good", `{"success":true}`, 200, nil},
		{"rejected", "bad", `{"success":false,"error-codes":["invalid-input-response"]}`, 200, ErrRejected},
		{"reused", "old", `{"success":false,"error-codes":["timeout-or-duplicate"]}`, 200, ErrRejected},
		{"wrong secret", "good", `{"success":false,"error-codes":["invalid-input-secret"]}`, 200, ErrUnavailable},
		{"cloudflare down", "good", `<html>`, 502, ErrUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.FormValue("secret") != "s3" || r.FormValue("response") != tc.token || r.FormValue("remoteip") != "203.0.113.7" {
					t.Errorf("unexpected form: %v", r.Form)
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			err := New(Options{SecretKey: "s3", VerifyURL: srv.URL}).Verify(context.Background(), tc.token, "203.0.113.7")
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestVerifyRejectsWithoutRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("must not call Cloudflare") }))
	defer srv.Close()
	s := New(Options{SecretKey: "s3", VerifyURL: srv.URL})
	for _, token := range []string{"", "  ", strings.Repeat("x", maxTokenLen+1)} {
		if err := s.Verify(context.Background(), token, ""); !errors.Is(err, ErrRejected) {
			t.Fatalf("got %v, want ErrRejected", err)
		}
	}
}
