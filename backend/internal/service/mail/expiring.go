package mail

import (
	"html"
	"strings"
	"time"
)

// JobExpiringLetter — нагадування власнику бізнесу, що термін вакансії спливає.
func JobExpiringLetter(publicBase, recipientName, title string, expiresAt time.Time) Letter {
	return listingExpiringLetter(publicBase, "/servis/account/provider#vakansii", recipientName, title, expiresAt,
		"Термін вакансії", "Вакансія", "доступна", "вона", "Якщо ви ще шукаєте працівника, продовжте її на 30 днів у кабінеті")
}

// ClassifiedExpiringLetter — нагадування автору, що термін оголошення на форумі спливає.
func ClassifiedExpiringLetter(publicBase, recipientName, title string, expiresAt time.Time) Letter {
	return listingExpiringLetter(publicBase, "/servis/account/ogoloshennia", recipientName, title, expiresAt,
		"Термін оголошення", "Оголошення", "доступне", "воно", "Якщо воно ще актуальне, продовжте його на 30 днів у кабінеті")
}

func listingExpiringLetter(publicBase, path, recipientName, title string, expiresAt time.Time,
	term, noun, available, pronoun, advice string) Letter {
	base := strings.TrimRight(strings.TrimSpace(publicBase), "/")
	if base == "" {
		base = "https://gaido-ua.com"
	}
	url := base + path
	greeting := "Вітаємо!"
	if name := strings.TrimSpace(recipientName); name != "" {
		greeting = "Вітаємо, " + name + "!"
	}
	until := " буде " + available + " на Gaido до " + expiresAt.Format("02.01.2006") + ", потім " + pronoun + " перейде в архів."
	subject := term + " «" + title + "» спливає"
	text := greeting + "\n\n" +
		noun + " «" + title + "»" + until + "\n" +
		advice + ":\n" + url + "\n\n" +
		"З повагою,\nКоманда Gaido\n"
	p := `<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;">`
	body := p + noun + ` <strong>«` + html.EscapeString(title) + `»</strong>` + until + `</p>` +
		p + advice + `.</p>`
	return Letter{
		Subject: subject,
		Text:    text,
		HTML:    brandedHTML(subject, html.EscapeString(greeting), body, "Відкрити кабінет", url, ""),
	}
}
