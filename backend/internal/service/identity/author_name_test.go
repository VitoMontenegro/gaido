package identity

import "testing"

func TestAuthorName(t *testing.T) {
	cases := []struct{ first, last, name, initials string }{
		{"Олег", "Петренко", "Олег П.", "ОП"},
		{"Петренко", "Олег", "Олег П.", "ОП"},
		{"Олег Петренко", "", "Олег П.", "ОП"},
		{"Петренко Олег", "", "Олег П.", "ОП"},
		{"Олег", "", "Олег", "О"},
		{"", "Петренко", "П.", "П"},
		{"", "Олег", "Олег", "О"},
		{"Олег", "Тур", "Олег Т.", "ОТ"},
		{"Анна Марія", "Коваль", "Анна К.", "АК"},
		{"  ", "", "Пасажир", "П"},
	}
	for _, c := range cases {
		name, initials := AuthorName(c.first, c.last)
		if name != c.name || initials != c.initials {
			t.Errorf("AuthorName(%q, %q) = %q, %q; want %q, %q", c.first, c.last, name, initials, c.name, c.initials)
		}
	}
}
