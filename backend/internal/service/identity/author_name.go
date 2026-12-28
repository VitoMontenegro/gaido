package identity

import "strings"

// authorNameFallback — підпис відгуку, коли в акаунті немає імені.
const authorNameFallback = "Пасажир"

// AuthorName повертає публічне імʼя автора відгуку та його ініціали: «Олег П.», «ОП».
// На відміну від PublicName, автор — завжди людина: назв компаній тут не буває,
// а прізвище ніколи не віддається повністю. Логін не використовується — він може бути прізвищем.
func AuthorName(first, last string) (name, initials string) {
	given, surname := strings.Fields(first), strings.Fields(last)
	if len(surname) > 0 && isGivenName(surname[0]) && (len(given) == 0 || !isGivenName(given[0])) {
		given, surname = surname, given // імʼя і прізвище переплутано в акаунті
	}

	name = authorNameFallback
	if len(given) > 0 {
		// У полі імені буває «Петренко Іван»: беремо відоме імʼя, решта — прізвище.
		pick := 0
		for i, w := range given {
			if isGivenName(w) {
				pick = i
				break
			}
		}
		name = given[pick]
		if len(surname) == 0 {
			surname = append(given[:pick:pick], given[pick+1:]...)
		}
	}
	short := ""
	if len(surname) > 0 {
		short = initial(surname[0])
	}
	switch {
	case short == "":
		return name, strings.TrimSuffix(initial(name), ".")
	case len(given) == 0:
		return short, strings.TrimSuffix(short, ".")
	default:
		return name + " " + short, strings.TrimSuffix(initial(name), ".") + strings.TrimSuffix(short, ".")
	}
}
