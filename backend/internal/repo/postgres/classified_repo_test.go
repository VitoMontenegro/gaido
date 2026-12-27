package postgres

import "testing"

func TestClassifiedAuthorName(t *testing.T) {
	for _, tc := range []struct{ first, last, want string }{
		{"Олена", "Коваль", "Олена К."},
		{"Коваль", "Олена", "Олена К."},
		{"Олена", "", "Олена"},
		{"Олена Коваль", "", "Олена К."},
		{"", "Коваль", "Користувач"},
		{"", "", "Користувач"},
	} {
		if got := classifiedAuthorName(tc.first, tc.last); got != tc.want {
			t.Errorf("%q %q: got %q, want %q", tc.first, tc.last, got, tc.want)
		}
	}
}
