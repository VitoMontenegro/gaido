package tour

import (
	"errors"
	"sort"
	"time"
)

// Частота повторення заїздів.
const (
	RepeatOnce    = "once"
	RepeatWeekly  = "weekly"
	RepeatMonthly = "monthly"
)

// Recurrence — налаштування повторення: від дати першого заїзду до дати закінчення
// (включно) з кроком Interval тижнів або місяців. Для щотижневого повторення можна
// вказати кілька днів тижня (0 — неділя … 6 — субота); якщо не вказано — день першого заїзду.
type Recurrence struct {
	Start     Date   `json:"start_date"`
	Frequency string `json:"frequency"`
	Interval  int    `json:"interval"`
	Weekdays  []int  `json:"weekdays"`
	Until     Date   `json:"until"`
}

var (
	ErrRecurrenceUntil    = errors.New("Вкажіть дату, до якої повторювати заїзди")
	ErrRecurrenceTooMany  = errors.New("Забагато заїздів за один раз (максимум 200). Зменште період")
	ErrRecurrenceInterval = errors.New("Інтервал повторення — від 1 до 12")
	ErrRecurrenceFreq     = errors.New("Невідомий тип повторення")
)

// GenerateStarts повертає дати початку заїздів за правилом повторення.
// Дати в минулому пропускаються; результат відсортовано і без дублікатів.
func GenerateStarts(r Recurrence, today Date) ([]Date, error) {
	if err := ValidateDepartureStart(r.Start, today); err != nil {
		return nil, err
	}
	freq := r.Frequency
	if freq == "" {
		freq = RepeatOnce
	}
	if freq == RepeatOnce {
		return []Date{r.Start}, nil
	}
	interval := r.Interval
	if interval == 0 {
		interval = 1
	}
	if interval < 1 || interval > 12 {
		return nil, ErrRecurrenceInterval
	}
	if r.Until.IsZero() || r.Until.Before(r.Start.Time) {
		return nil, ErrRecurrenceUntil
	}
	limit := today.AddDays(MaxHorizonDays)
	until := r.Until
	if until.After(limit.Time) {
		until = limit
	}

	var out []Date
	push := func(d Date) error {
		if d.Before(today.Time) {
			return nil
		}
		out = append(out, d)
		if len(out) > MaxDeparturesBatch {
			return ErrRecurrenceTooMany
		}
		return nil
	}

	switch freq {
	case RepeatWeekly:
		days := map[time.Weekday]bool{}
		for _, w := range r.Weekdays {
			if w >= 0 && w <= 6 {
				days[time.Weekday(w)] = true
			}
		}
		if len(days) == 0 {
			days[r.Start.Weekday()] = true
		}
		weekStart := mondayOf(r.Start)
		for d := r.Start; !d.After(until.Time); d = d.AddDays(1) {
			if !days[d.Weekday()] {
				continue
			}
			weeks := int(mondayOf(d).Sub(weekStart.Time).Hours()/24) / 7
			if weeks%interval != 0 {
				continue
			}
			if err := push(d); err != nil {
				return nil, err
			}
		}
	case RepeatMonthly:
		day := r.Start.Day()
		for k := 0; ; k++ {
			t := time.Date(r.Start.Year(), r.Start.Month()+time.Month(k*interval), day, 0, 0, 0, 0, time.UTC)
			if t.After(until.Time) {
				break
			}
			if t.Day() != day {
				// У місяці немає такого числа (напр. 31) — пропускаємо.
				continue
			}
			if err := push(NewDate(t)); err != nil {
				return nil, err
			}
			if k > 12*40 {
				break
			}
		}
	default:
		return nil, ErrRecurrenceFreq
	}
	return dedupeDates(out), nil
}

func mondayOf(d Date) Date {
	offset := (int(d.Weekday()) + 6) % 7
	return d.AddDays(-offset)
}

func dedupeDates(in []Date) []Date {
	sort.Slice(in, func(i, j int) bool { return in[i].Before(in[j].Time) })
	out := in[:0]
	for i, d := range in {
		if i > 0 && d.Equal(in[i-1].Time) {
			continue
		}
		out = append(out, d)
	}
	return out
}
