package mail

import (
	"fmt"
	"html"
	"strings"
)

const adminToursURL = "https://gaido-ua.com/admin/tours"

// TourSubmittedAdminLetter — лист адміністратору про новий тур (або зміни) на модерації.
func TourSubmittedAdminLetter(organizerName, tourTitle string, tourID int64) Letter {
	org := strings.TrimSpace(organizerName)
	if org == "" {
		org = "Організатор"
	}
	title := strings.TrimSpace(tourTitle)
	if title == "" {
		title = fmt.Sprintf("Тур #%d", tourID)
	}
	subject := fmt.Sprintf("Новий тур на модерації: %s", title)
	text := fmt.Sprintf(
		"Організатор %s надіслав тур «%s» (#%d) на погодження.\n\n"+
			"Зв'яжіться з організатором для уточнення оплати та публікації.\n\n"+
			"Відкрити чергу в адмінці:\n%s\n",
		org, title, tourID, adminToursURL,
	)
	body := fmt.Sprintf(
		`<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;">Організатор <strong>%s</strong> надіслав тур <strong>«%s»</strong> (#%d) на погодження.</p>`+
			`<p style="margin:0 0 8px;font-size:16px;line-height:1.6;color:#3f3f3f;">Зв'яжіться з організатором для оплати та публікації туру в каталозі.</p>`,
		html.EscapeString(org), html.EscapeString(title), tourID,
	)
	return Letter{
		Subject: subject,
		Text:    text,
		HTML:    brandedHTML(subject, "Новий тур на погодженні", body, "Відкрити в адмінці", adminToursURL, ""),
	}
}

// TourSubmittedOrganizerLetter — підтвердження організатору після відправки туру на модерацію.
func TourSubmittedOrganizerLetter(organizerName, tourTitle string, tourID int64) Letter {
	org := strings.TrimSpace(organizerName)
	if org == "" {
		org = "вітаємо"
	}
	title := strings.TrimSpace(tourTitle)
	if title == "" {
		title = fmt.Sprintf("Тур #%d", tourID)
	}
	editURL := fmt.Sprintf("%s/account/tours/%d/edit", guidesPublicURL, tourID)
	subject := fmt.Sprintf("Тур «%s» надіслано на модерацію", title)
	text := fmt.Sprintf(
		"Вітаємо, %s!\n\n"+
			"Ваш тур «%s» надіслано на модерацію.\n"+
			"Очікуйте, з вами зв'яжеться адміністрація щодо оплати та публікації.\n\n"+
			"Переглянути статус у кабінеті:\n%s\n\n"+
			"З повагою,\nКоманда Gaido\n",
		org, title, editURL,
	)
	body := fmt.Sprintf(
		`<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;">Вітаємо, %s!</p>`+
			`<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;">Ваш тур <strong>«%s»</strong> успішно надіслано на модерацію.</p>`+
			`<p style="margin:0 0 8px;font-size:16px;line-height:1.6;color:#3f3f3f;">Очікуйте, з вами зв'яжеться адміністрація щодо оплати та публікації.</p>`,
		html.EscapeString(org), html.EscapeString(title),
	)
	return Letter{
		Subject: subject,
		Text:    text,
		HTML:    brandedHTML(subject, "Тур надіслано на модерацію", body, "Відкрити кабінет", editURL, ""),
	}
}

// TourInquiryNewOrganizerLetter — лист організатору про нову заявку на тур.
func TourInquiryNewOrganizerLetter(organizerName, touristName, tourTitle, dateRange string, partySize int, contact string, inquiryID int64) Letter {
	tourist := strings.TrimSpace(touristName)
	if tourist == "" {
		tourist = "Мандрівник"
	}
	threadURL := fmt.Sprintf("%s/account/tours/inquiries/%d", guidesPublicURL, inquiryID)
	subject := fmt.Sprintf("Нова заявка на тур «%s»", tourTitle)
	contactLine := ""
	contactHTML := ""
	if strings.TrimSpace(contact) != "" {
		contactLine = "Контакт: " + contact + "\n"
		contactHTML = fmt.Sprintf(`<p style="margin:0 0 12px;font-size:15px;color:#3f3f3f;"><strong>Контакт:</strong> %s</p>`, html.EscapeString(contact))
	}
	text := fmt.Sprintf(
		"Вітаємо, %s!\n\n"+
			"Надійшла нова заявка на тур «%s».\n"+
			"Мандрівник: %s\n"+
			"Заїзд: %s\n"+
			"Учасників: %d\n"+
			"%s\n"+
			"Відповісти в чаті:\n%s\n\n"+
			"З повагою,\nКоманда Gaido\n",
		organizerName, tourTitle, tourist, dateRange, partySize, contactLine, threadURL,
	)
	body := fmt.Sprintf(
		`<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;">Надійшла нова заявка на тур <strong>«%s»</strong>.</p>`+
			`<p style="margin:0 0 6px;font-size:15px;color:#3f3f3f;"><strong>Мандрівник:</strong> %s</p>`+
			`<p style="margin:0 0 6px;font-size:15px;color:#3f3f3f;"><strong>Заїзд:</strong> %s</p>`+
			`<p style="margin:0 0 6px;font-size:15px;color:#3f3f3f;"><strong>Учасників:</strong> %d</p>`+
			contactHTML,
		html.EscapeString(tourTitle), html.EscapeString(tourist), html.EscapeString(dateRange), partySize,
	)
	return Letter{
		Subject: subject,
		Text:    text,
		HTML:    brandedHTML(subject, "Нова заявка на тур", body, "Відкрити заявку", threadURL, ""),
	}
}

// TourInquiryConfirmedTouristLetter — лист клієнту про підтвердження заявки на тур.
func TourInquiryConfirmedTouristLetter(touristName, organizerName, tourTitle, dateRange string, partySize int, inquiryID int64) Letter {
	tourist := strings.TrimSpace(touristName)
	if tourist == "" {
		tourist = "друже"
	}
	threadURL := fmt.Sprintf("%s/account/tour-inquiries/%d", guidesPublicURL, inquiryID)
	subject := fmt.Sprintf("Заявку на тур «%s» підтверджено", tourTitle)
	text := fmt.Sprintf(
		"Вітаємо, %s!\n\n"+
			"Організатор %s підтвердив вашу участь у турі «%s».\n"+
			"Заїзд: %s\n"+
			"Учасників: %d\n\n"+
			"Деталі та чат з організатором:\n%s\n\n"+
			"З повагою,\nКоманда Gaido\n",
		tourist, organizerName, tourTitle, dateRange, partySize, threadURL,
	)
	body := fmt.Sprintf(
		`<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;">Вітаємо, %s!</p>`+
			`<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;">Організатор <strong>%s</strong> підтвердив вашу участь у турі <strong>«%s»</strong>. Місця зарезервовано.</p>`+
			`<p style="margin:0 0 6px;font-size:15px;color:#3f3f3f;"><strong>Заїзд:</strong> %s</p>`+
			`<p style="margin:0 0 12px;font-size:15px;color:#3f3f3f;"><strong>Учасників:</strong> %d</p>`,
		html.EscapeString(tourist), html.EscapeString(organizerName), html.EscapeString(tourTitle), html.EscapeString(dateRange), partySize,
	)
	return Letter{
		Subject: subject,
		Text:    text,
		HTML:    brandedHTML(subject, "Участь у турі підтверджено", body, "Відкрити чат", threadURL, ""),
	}
}

// ExcursionMigratedGuideLetter — лист гіду про перенесення багатоденної екскурсії до розділу «Тури».
func ExcursionMigratedGuideLetter(guideName, excursionTitle string, tourID int64) Letter {
	name := strings.TrimSpace(guideName)
	if name == "" {
		name = "вітаємо"
	}
	editURL := fmt.Sprintf("%s/account/tours/%d/edit", guidesPublicURL, tourID)
	subject := fmt.Sprintf("Екскурсію «%s» перенесено до розділу «Тури»", excursionTitle)
	text := fmt.Sprintf(
		"Вітаємо, %s!\n\n"+
			"Вашу екскурсію «%s» перенесено до розділу «Тури» (тривалість перевищує 24 години).\n"+
			"Публікація в розділі «Тури» платна і підтверджується адміністратором після оплати.\n"+
			"Адміністратор зв'яжеться з вами для уточнення оплати.\n\n"+
			"Переглянути тур у кабінеті:\n%s\n\n"+
			"З повагою,\nКоманда Gaido\n",
		name, excursionTitle, editURL,
	)
	body := fmt.Sprintf(
		`<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;">Вітаємо, %s!</p>`+
			`<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;">Вашу екскурсію <strong>«%s»</strong> перенесено до розділу «Тури».</p>`+
			`<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;">Публікація в розділі «Тури» платна і підтверджується адміністратором після оплати. Адміністратор зв'яжеться з вами для уточнення оплати.</p>`,
		html.EscapeString(name), html.EscapeString(excursionTitle),
	)
	return Letter{
		Subject: subject,
		Text:    text,
		HTML:    brandedHTML(subject, "Екскурсію перенесено до «Турів»", body, "Відкрити тур", editURL, ""),
	}
}

// ExcursionMigratedAdminSummaryLetter — зведення адміністратору про перенесені екскурсії.
func ExcursionMigratedAdminSummaryLetter(lines []string) Letter {
	subject := fmt.Sprintf("Перенесено екскурсій у розділ «Тури»: %d", len(lines))
	text := "Наступні екскурсії (>24 год) перенесено до розділу «Тури» (статус: очікує оплати / підтвердження):\n\n" +
		strings.Join(lines, "\n") + "\n\nАдмінка турів:\n" + adminToursURL + "\n"
	var li strings.Builder
	for _, l := range lines {
		li.WriteString("<li>")
		li.WriteString(html.EscapeString(l))
		li.WriteString("</li>")
	}
	body := `<p style="margin:0 0 12px;font-size:16px;line-height:1.6;color:#3f3f3f;">Перенесено екскурсій у «Тури» (очікують оплати та підтвердження):</p>` +
		`<ul style="margin:0 0 16px;padding-left:20px;font-size:14px;line-height:1.6;color:#3f3f3f;">` + li.String() + `</ul>`
	return Letter{
		Subject: subject,
		Text:    text,
		HTML:    brandedHTML(subject, "Перенесення екскурсій у «Тури»", body, "Відкрити адмінку турів", adminToursURL, ""),
	}
}
