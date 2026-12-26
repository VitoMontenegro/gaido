package identity

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// brandWords — ознаки назви компанії: такі назви публікуємо без змін.
var brandWords = map[string]bool{
	"тур": true, "тури": true, "турс": true, "tour": true, "tours": true, "travel": true, "travels": true,
	"trip": true, "trips": true, "клуб": true, "club": true, "студія": true, "studio": true, "бюро": true,
	"школа": true, "school": true, "центр": true, "center": true, "centre": true, "team": true, "команда": true,
	"тов": true, "llc": true, "ltd": true, "gmbh": true, "group": true,
}

var brandStems = []string{"екскурс", "excurs", "агенц", "agenc", "подорож", "компан", "compan"}

// PublicName повертає імʼя для відвідувачів: «Катерина Гайдова» → «Катерина Г.».
// first і last — імʼя та прізвище з профілю або акаунта, якщо відомі.
// Назви компаній лишаються без змін.
func PublicName(first, last, display string) string {
	name, _ := publicNameParts(first, last, display)
	return name
}

// GuideSlug — адреса гіда без прізвища: «kateryna-1234». ID робить її унікальною.
func GuideSlug(first, last, display string, id int64) string {
	_, given := publicNameParts(first, last, display)
	base := strings.ReplaceAll(underscoreSlug(normalizeName(given)), "_", "-")
	if len(base) > 60 {
		base = strings.Trim(base[:60], "-")
	}
	if base == "" {
		base = "guide"
	}
	return base + "-" + strconv.FormatInt(id, 10)
}

// publicNameParts повертає публічне імʼя та його частину без ініціала прізвища.
func publicNameParts(first, last, display string) (public, given string) {
	first, last = strings.TrimSpace(first), strings.TrimSpace(last)
	if !isGivenName(first) && isGivenName(last) {
		first, last = last, first // імʼя і прізвище переплутано в акаунті
	}
	words := strings.Fields(display)
	if len(words) == 0 {
		words = strings.Fields(first + " " + last)
	}
	whole := strings.Join(words, " ")
	if len(words) == 0 {
		return "", ""
	}
	if len(words) == 1 {
		if first != "" && last != "" && sameName(words[0], last) && !sameName(words[0], first) {
			return first + " " + initial(last), first
		}
		return whole, whole
	}

	surname, size, sure := surnameIndex(first, last, words)
	skip := surname
	if !sure {
		skip = -1
	}
	if surname < 0 || isBrand(words, skip) {
		return whole, whole
	}
	givenWords := make([]string, 0, len(words)-size)
	givenWords = append(givenWords, words[:surname]...)
	givenWords = append(givenWords, words[surname+size:]...)
	at := surname
	if at == 0 {
		at = len(givenWords) // «Гайдова Катерина» → «Катерина Г.»
	}
	out := make([]string, 0, len(words))
	out = append(out, givenWords[:at]...)
	out = append(out, initial(words[surname]))
	out = append(out, givenWords[at:]...)
	return strings.Join(out, " "), strings.Join(givenWords, " ")
}

// surnameIndex повертає позицію прізвища та кількість слів у ньому («van Eck» — два);
// sure — імʼя чи прізвище збіглося з відомим.
func surnameIndex(first, last string, words []string) (index, size int, sure bool) {
	if n := len(strings.Fields(last)); n > 1 {
		for i := len(words) - n; i >= 0; i-- {
			if n < len(words) && sameName(strings.Join(words[i:i+n], " "), last) {
				return i, n, true
			}
		}
	}
	if last != "" {
		for i := len(words) - 1; i >= 0; i-- {
			if sameName(words[i], last) && !(first != "" && sameName(words[i], first)) {
				return i, 1, true
			}
		}
	}
	if len(words) > 3 {
		return -1, 1, false
	}
	for _, w := range words {
		if !looksLikeName(w) {
			return -1, 1, false
		}
	}
	if len(words) == 3 {
		switch {
		case isPatronymic(words[2]):
			return 0, 1, true
		case isPatronymic(words[1]):
			return 2, 1, true
		}
	}
	if first != "" {
		if sameName(words[0], first) {
			return len(words) - 1, 1, true
		}
		if sameName(words[len(words)-1], first) {
			return 0, 1, true
		}
	}
	if len(words) == 2 {
		switch a, b := isGivenName(words[0]), isGivenName(words[1]); {
		case b && !a:
			return 0, 1, false
		case a:
			return 1, 1, false
		}
	}
	// Імʼя власника відоме, але в назві його немає: це назва проєкту.
	if (first != "" && last != "") || len(words) != 2 {
		return -1, 1, false
	}
	return 1, 1, false
}

func isBrand(words []string, skip int) bool {
	for i, w := range words {
		if i == skip {
			continue
		}
		w = strings.Trim(strings.ToLower(w), ".,«»\"'()")
		if brandWords[w] {
			return true
		}
		for _, stem := range brandStems {
			if strings.HasPrefix(w, stem) {
				return true
			}
		}
	}
	return false
}

func isPatronymic(w string) bool {
	w = strings.ToLower(w)
	return strings.HasSuffix(w, "івна") || strings.HasSuffix(w, "ївна") || strings.HasSuffix(w, "ович") || strings.HasSuffix(w, "йович")
}

func looksLikeName(w string) bool {
	r, _ := utf8.DecodeRuneInString(w)
	if !unicode.IsUpper(r) || utf8.RuneCountInString(w) < 2 {
		return false
	}
	for _, r := range w {
		if !unicode.IsLetter(r) && r != '-' && r != '\'' && r != '’' && r != 'ʼ' {
			return false
		}
	}
	return true
}

// sameName порівнює імена незалежно від кирилиці чи латиниці: «Гайдова» = «Haidova» = «Gaydova».
func sameName(a, b string) bool {
	ka, kb := nameKey(a), nameKey(b)
	if ka == "" || kb == "" {
		return false
	}
	if ka == kb {
		return true
	}
	sa, sb := consonants(ka), consonants(kb)
	return len(sa) >= 3 && sa == sb && ka[0] == kb[0]
}

func nameKey(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(underscoreSlug(normalizeName(s)), "_", ""), "g", "h")
}

func consonants(s string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune("aeiouyj", r) {
			return -1
		}
		return r
	}, s)
}

func initial(word string) string {
	for _, r := range word {
		if unicode.IsLetter(r) {
			return string(unicode.ToUpper(r)) + "."
		}
	}
	return ""
}
