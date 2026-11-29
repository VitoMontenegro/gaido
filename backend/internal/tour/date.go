package tour

import (
	"encoding/json"
	"strings"
	"time"
)

const dateLayout = "2006-01-02"

// Date — календарна дата без часу (YYYY-MM-DD у JSON).
type Date struct{ time.Time }

func NewDate(t time.Time) Date {
	return Date{time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)}
}

func ParseDate(s string) (Date, bool) {
	t, err := time.Parse(dateLayout, strings.TrimSpace(s))
	if err != nil {
		return Date{}, false
	}
	return NewDate(t), true
}

func (d Date) String() string {
	if d.IsZero() {
		return ""
	}
	return d.Format(dateLayout)
}

func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(d.Format(dateLayout))
}

func (d *Date) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if s == "" {
		*d = Date{}
		return nil
	}
	p, ok := ParseDate(s)
	if !ok {
		return &time.ParseError{Layout: dateLayout, Value: s}
	}
	*d = p
	return nil
}

// AddDays повертає дату через n днів.
func (d Date) AddDays(n int) Date { return NewDate(d.AddDate(0, 0, n)) }

// EndForDuration — дата закінчення заїзду: початок + (тривалість − 1) днів.
func EndForDuration(start Date, durationDays int) Date {
	if durationDays < 1 {
		durationDays = 1
	}
	return start.AddDays(durationDays - 1)
}

// kyiv — часовий пояс, за яким визначається «сьогодні» для сайту.
var kyiv = func() *time.Location {
	if loc, err := time.LoadLocation("Europe/Kyiv"); err == nil {
		return loc
	}
	return time.UTC
}()

// Today — поточна дата за київським часом.
func Today(now time.Time) Date { return NewDate(now.In(kyiv)) }
