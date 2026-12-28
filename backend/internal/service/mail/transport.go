package mail

import (
	"html"
	"strconv"
	"strings"
	"time"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

// TransportLetter — лист про рейс або бронювання перевезення.
func TransportLetter(publicBase, recipientName, kind string, n domain.TransportNotice) Letter {
	base := strings.TrimRight(strings.TrimSpace(publicBase), "/")
	if base == "" {
		base = "https://gaido-ua.com"
	}
	route := n.Route
	if route == "" {
		route = "рейс №" + strconv.FormatInt(n.RideID, 10)
	}
	var subject, button, url string
	var lines []string
	add := func(s string) { lines = append(lines, s) }
	switch kind {
	case domain.NoticeTransportBookingCancelled, domain.NoticeTransportBookingChanged:
		button, url = "Мої бронювання", base+"/vezu/account/bookings"
		if kind == domain.NoticeTransportBookingCancelled {
			subject = "Поїздку " + route + " скасовано"
			add("Перевізник " + n.Carrier + " скасував поїздку " + route + " " + transportDate(n.Date) + ". Ваше бронювання більше не діє.")
			add("Якщо ви вносили передоплату, зверніться до перевізника. Інший рейс можна знайти на Gaido.")
		} else {
			subject = "Зміни в поїздці " + route
			add("Перевізник " + n.Carrier + " змінив поїздку " + route + " " + transportDate(n.Date) + ". Бронювання лишається чинним.")
			for _, c := range n.Changes {
				add(transportChangeLine(c))
			}
			add("Якщо новий розклад вам не підходить, звʼяжіться з перевізником.")
		}
	case domain.NoticeTransportRidePublished:
		subject, button, url = "Рейс "+route+" опубліковано", "Мої рейси", base+"/vezu/account/rides"
		add("Модератор схвалив рейс " + route + ". Його вже видно в пошуку.")
	case domain.NoticeTransportRideNeedsChanges:
		subject, button = "Рейс "+route+" потребує змін", "Редагувати рейс"
		url = base + "/vezu/account/rides/" + strconv.FormatInt(n.RideID, 10) + "/edit"
		add("Модератор повернув рейс " + route + " на доопрацювання.")
		add("Причина: " + n.Reason)
	case domain.NoticeTransportRideCancelled:
		subject, button, url = "Рейс "+route+" скасовано", "Мої рейси", base+"/vezu/account/rides"
		add("Ви скасували рейс " + route + ".")
		add(transportCancelledBookings(n.Bookings))
	default:
		subject, button = "Виїзди "+route+" скасовано", "Керувати датами"
		url = base + "/vezu/account/rides/" + strconv.FormatInt(n.RideID, 10) + "/dates"
		dates := make([]string, len(n.Dates))
		for i, d := range n.Dates {
			dates[i] = transportDate(d)
		}
		add("Ви скасували виїзди " + route + ": " + strings.Join(dates, ", ") + ".")
		add(transportCancelledBookings(n.Bookings))
	}

	greeting := "Вітаємо!"
	if name := strings.TrimSpace(recipientName); name != "" {
		greeting = "Вітаємо, " + name + "!"
	}
	var body strings.Builder
	for _, l := range lines {
		body.WriteString(`<p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#3f3f3f;white-space:pre-line;">` + html.EscapeString(l) + `</p>`)
	}
	return Letter{
		Subject: subject,
		Text:    greeting + "\n\n" + strings.Join(lines, "\n\n") + "\n\n" + button + ":\n" + url + "\n\nЗ повагою,\nКоманда Gaido\n",
		HTML:    brandedHTML(subject, html.EscapeString(greeting), body.String(), button, url, ""),
	}
}

func transportCancelledBookings(n int) string {
	if n == 0 {
		return "Активних бронювань на них не було."
	}
	return "Скасовано бронювань: " + strconv.Itoa(n) + ". Пасажирів сповіщено."
}

func transportChangeLine(c domain.TransportNoticeChange) string {
	names := map[string]string{"board": "Посадка", "alight": "Прибуття", "from_place": "Місце посадки", "to_place": "Місце висадки", "vehicle": "Авто"}
	value := func(s string) string {
		if s == "" {
			return "не вказано"
		}
		if t, err := time.Parse("2006-01-02T15:04", s); err == nil && (c.Field == "board" || c.Field == "alight") {
			return t.Format("02.01.2006, 15:04")
		}
		return s
	}
	return names[c.Field] + ": " + value(c.New) + " (було: " + value(c.Old) + ")"
}

func transportDate(iso string) string {
	if t, err := time.Parse(time.DateOnly, iso); err == nil {
		return t.Format("02.01.2006")
	}
	return iso
}
