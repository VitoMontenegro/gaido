package mail

import (
	"html"
	"strings"
	"time"
)

// JobExpiringLetter — нагадування власнику бізнесу, що термін вакансії спливає.
func JobExpiringLetter(publicBase, recipientName, title string, expiresAt time.Time) Letter {
	base := strings.TrimRight(strings.TrimSpace(publicBase), "/")
	if base == "" {
		base = "https://gaido-ua.com"
	}
	url := base + "/servis/account/provider#vakansii"
	greeting := "Вітаємо!"
	if name := strings.TrimSpace(recipientName); name != "" {
		greeting = "Вітаємо, " + name + "!"
	}
	date := expiresAt.Format("02.01.2006")
	subject := "Термін вакансії «" + title + "» спливає"
	text := greeting + "\n\n" +
		"Вакансія «" + title + "» буде доступна на Gaido до " + date + ", потім вона перейде в архів.\n" +
		"Якщо ви ще шукаєте працівника, продовжте її на 30 днів у кабінеті:\n" + url + "\n\n" +
		"З повагою,\nКоманда Gaido\n"
	p := `<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;">`
	body := p + `Вакансія <strong>«` + html.EscapeString(title) + `»</strong> буде доступна на Gaido до ` + date + `, потім вона перейде в архів.</p>` +
		p + `Якщо ви ще шукаєте працівника, продовжте її на 30 днів у кабінеті.</p>`
	return Letter{
		Subject: subject,
		Text:    text,
		HTML:    brandedHTML(subject, html.EscapeString(greeting), body, "Відкрити кабінет", url, ""),
	}
}
