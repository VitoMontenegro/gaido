// Package turnstile перевіряє токени Cloudflare Turnstile на сервері.
// Без секретного ключа перевірка вимкнена.
package turnstile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	maxTokenLen      = 2048
)

var (
	// ErrRejected — токен відсутній, недійсний, прострочений або вже використаний.
	ErrRejected = errors.New("turnstile: challenge failed")
	// ErrUnavailable — перевірку не вдалося виконати: мережа, збій Cloudflare або хибний ключ.
	ErrUnavailable = errors.New("turnstile: verification unavailable")
)

type Options struct {
	SecretKey string
	VerifyURL string       // лише для тестів; типово адреса Cloudflare
	Client    *http.Client // типово клієнт із тайм-аутом 10 с
}

type Service struct {
	secret    string
	verifyURL string
	client    *http.Client
}

func New(opts Options) *Service {
	s := &Service{secret: strings.TrimSpace(opts.SecretKey), verifyURL: opts.VerifyURL, client: opts.Client}
	if s.verifyURL == "" {
		s.verifyURL = defaultVerifyURL
	}
	if s.client == nil {
		s.client = &http.Client{Timeout: 10 * time.Second}
	}
	return s
}

func (s *Service) Enabled() bool { return s != nil && s.secret != "" }

// Verify повертає nil, якщо токен дійсний або перевірка вимкнена.
// Токен одноразовий, тому викликайте Verify після перевірки решти полів форми.
func (s *Service) Verify(ctx context.Context, token, remoteIP string) error {
	if !s.Enabled() {
		return nil
	}
	token = strings.TrimSpace(token)
	if token == "" || len(token) > maxTokenLen {
		return ErrRejected
	}
	form := url.Values{"secret": {s.secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.verifyURL, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer res.Body.Close()

	var body struct {
		Success    bool     `json:"success"`
		ErrorCodes []string `json:"error-codes"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&body); err != nil {
		return fmt.Errorf("%w: status %d: %v", ErrUnavailable, res.StatusCode, err)
	}
	if body.Success {
		return nil
	}
	for _, code := range body.ErrorCodes {
		switch code {
		case "missing-input-secret", "invalid-input-secret", "internal-error", "bad-request":
			return fmt.Errorf("%w: %s", ErrUnavailable, code)
		}
	}
	return fmt.Errorf("%w: %s", ErrRejected, strings.Join(body.ErrorCodes, ","))
}
