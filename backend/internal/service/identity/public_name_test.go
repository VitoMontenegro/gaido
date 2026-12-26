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
		// Імʼя і прізвище переплутано в акаунті.
		{"Лісова", "Наталія", "Лісова Наталія", "Наталія Л.", "nataliia-7"},
		{"Lisova", "Zhanna", "Lisova Zhanna", "Zhanna L.", "zhanna-7"},
		{"", "", "Лісова Наталія", "Наталія Л.", "nataliia-7"},
		{"Роберт", "Роман", "Роберт Роман", "Роберт Р.", "robert-7"},
		// Прізвище з кількох слів.
		{"Olena", "van Dam", "Olena van Dam", "Olena V.", "olena-7"},
		{"Olena", "Koval Martin", "Olena Koval Martin", "Olena K.", "olena-7"},
		// Акаунт названо інакше, ніж профіль.
		{"Zeno", "Koval", "Євгеній Шевченко", "Євгеній Ш.", "ievheniy-7"},
		{"Марія", "Коваль", "Олена Тур", "Олена Тур", "olena-tur-7"},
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
