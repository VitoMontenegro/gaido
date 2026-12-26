package identity

import "testing"

func TestPublicName(t *testing.T) {
	tests := []struct{ first, last, display, want, slug string }{
		{"Катерина", "Гайдова", "Катерина Гайдова", "Катерина Г.", "kateryna-7"},
		{"Катерина", "Гайдова", "Гайдова Катерина", "Катерина Г.", "kateryna-7"},
		{"Катерина", "Гайдова", "Kateryna Gaydova", "Kateryna G.", "kateryna-7"},
		{"Катерина", "Гайдова", "", "Катерина Г.", "kateryna-7"},
		{"Катерина", "Гайдова", "Гайдова", "Катерина Г.", "kateryna-7"},
		{"", "", "Марія Коваль-Шевчук", "Марія К.", "mariia-7"},
		{"", "", "Коваль Марія Іванівна", "Марія Іванівна К.", "mariia-ivanivna-7"},
		{"Марія", "Коваль", "Гід Марія Коваль", "Гід Марія К.", "hid-mariia-7"},
		{"", "", "Катерина", "Катерина", "kateryna-7"},
		{"", "", "Катерина Г.", "Катерина Г.", "kateryna-h-7"},
		{"Марія", "Коваль", "Prague Stories", "Prague Stories", "prague-stories-7"},
		{"", "", "Прага Тур", "Прага Тур", "praha-tur-7"},
		{"Іван", "Турчин", "Іван Турчин", "Іван Т.", "ivan-7"},
		{"", "", "«Мандри Європою»", "«Мандри Європою»", "mandry-ievropoiu-7"},
		{"", "", "", "", "guide-7"},
	}
	for _, tt := range tests {
		if got := PublicName(tt.first, tt.last, tt.display); got != tt.want {
			t.Errorf("PublicName(%q,%q,%q) = %q, want %q", tt.first, tt.last, tt.display, got, tt.want)
		}
		if got := GuideSlug(tt.first, tt.last, tt.display, 7); got != tt.slug {
			t.Errorf("GuideSlug(%q) = %q, want %q", tt.display, got, tt.slug)
		}
	}
}
