package tour

import (
	"encoding/json"
	"testing"
	"time"
)

func d(s string) Date {
	v, ok := ParseDate(s)
	if !ok {
		panic(s)
	}
	return v
}

func validFields() Fields {
	cid := int64(1)
	return Fields{Title: "Карпати за 3 дні", CountryID: &cid, DurationDays: 3, Price: 250, Currency: "EUR", MaxParticipants: 12}
}

func TestValidateFieldsRequired(t *testing.T) {
	if errs := ValidateFields(validFields()); len(errs) != 0 {
		t.Fatalf("valid fields rejected: %+v", errs)
	}
	f := validFields()
	f.DurationDays = 1
	errs := ValidateFields(f)
	if len(errs) != 1 || errs[0].Field != "duration_days" {
		t.Fatalf("one-day tour must be rejected: %+v", errs)
	}
	empty := ValidateFields(Fields{})
	want := map[string]bool{"title": true, "country_id": true, "duration_days": true, "price": true, "currency": true, "max_participants": true}
	for _, e := range empty {
		delete(want, e.Field)
	}
	if len(want) != 0 {
		t.Fatalf("missing required errors: %v", want)
	}
}

func TestValidateProgramWithinDuration(t *testing.T) {
	f := validFields()
	f.Content.Program = []ProgramDay{{Day: 1, Title: "a"}, {Day: 4, Title: "b"}}
	errs := ValidateFields(f)
	if len(errs) != 1 || errs[0].Field != "content.program" {
		t.Fatalf("expected program error, got %+v", errs)
	}
}

func TestNormalize(t *testing.T) {
	f := Fields{Title: "  Тур  ", Currency: "eur", CategoryIDs: []int64{3, 3, 0, 5}}
	f.Content.Gallery = []string{" a.webp ", ""}
	f.Content.PriceIncludes = []string{"", " Проживання "}
	f.Content.Program = []ProgramDay{{Title: "Приїзд"}, {}}
	Normalize(&f, Sanitizers{})
	if f.Title != "Тур" || f.Currency != "EUR" || len(f.CategoryIDs) != 2 || f.CoverImageURL != "a.webp" {
		t.Fatalf("unexpected normalize result: %+v", f)
	}
	if len(f.Content.PriceIncludes) != 1 || len(f.Content.Program) != 1 || f.Content.Program[0].Day != 1 {
		t.Fatalf("unexpected content: %+v", f.Content)
	}
}

func TestEndForDuration(t *testing.T) {
	if got := EndForDuration(d("2026-12-30"), 4).String(); got != "2027-01-02" {
		t.Fatalf("end = %s", got)
	}
}

func TestGenerateWeekly(t *testing.T) {
	today := d("2026-11-29")
	got, err := GenerateStarts(Recurrence{Start: d("2026-12-05"), Frequency: RepeatWeekly, Interval: 1, Until: d("2026-12-31")}, today)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"2026-12-05", "2026-12-12", "2026-12-19", "2026-12-26"}
	assertDates(t, got, want)

	got, err = GenerateStarts(Recurrence{Start: d("2026-12-05"), Frequency: RepeatWeekly, Interval: 2, Weekdays: []int{6, 0}, Until: d("2026-12-31")}, today)
	if err != nil {
		t.Fatal(err)
	}
	assertDates(t, got, []string{"2026-12-05", "2026-12-06", "2026-12-19", "2026-12-20"})
}

func TestGenerateMonthlySkipsShortMonths(t *testing.T) {
	got, err := GenerateStarts(Recurrence{Start: d("2027-01-31"), Frequency: RepeatMonthly, Interval: 1, Until: d("2027-05-31")}, d("2026-11-29"))
	if err != nil {
		t.Fatal(err)
	}
	assertDates(t, got, []string{"2027-01-31", "2027-03-31", "2027-05-31"})
}

func TestGenerateErrors(t *testing.T) {
	today := d("2026-11-29")
	if _, err := GenerateStarts(Recurrence{Start: d("2026-11-01")}, today); err == nil {
		t.Fatal("past start must fail")
	}
	if _, err := GenerateStarts(Recurrence{Start: d("2026-12-01"), Frequency: RepeatWeekly}, today); err != ErrRecurrenceUntil {
		t.Fatalf("missing until: %v", err)
	}
	if _, err := GenerateStarts(Recurrence{Start: d("2026-12-01"), Frequency: RepeatWeekly, Weekdays: []int{0, 1, 2, 3, 4, 5, 6}, Until: d("2027-12-01")}, today); err != ErrRecurrenceTooMany {
		t.Fatalf("too many: %v", err)
	}
	once, err := GenerateStarts(Recurrence{Start: d("2026-12-01")}, today)
	if err != nil || len(once) != 1 {
		t.Fatalf("once: %v %v", once, err)
	}
}

func assertDates(t *testing.T, got []Date, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i].String() != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestApplyInquirySeatsIdempotent(t *testing.T) {
	// Підтвердження списує місця один раз.
	c, err := ApplyInquirySeats(InquiryBooked, 3, 0, 10, 12)
	if err != nil || c.Seats != 7 || c.Reserved != 3 || c.Delta != -3 {
		t.Fatalf("confirm: %+v %v", c, err)
	}
	// Повторне підтвердження нічого не змінює.
	c2, _ := ApplyInquirySeats(InquiryBooked, 3, c.Reserved, c.Seats, 12)
	if c2.Seats != 7 || c2.Delta != 0 {
		t.Fatalf("repeat confirm: %+v", c2)
	}
	// Завершення не повертає місця.
	c3, _ := ApplyInquirySeats(InquiryDone, 3, 3, 7, 12)
	if c3.Seats != 7 || c3.Reserved != 3 {
		t.Fatalf("done: %+v", c3)
	}
	// Скасування повертає місця один раз.
	c4, _ := ApplyInquirySeats(InquiryCancelled, 3, 3, 7, 12)
	if c4.Seats != 10 || c4.Reserved != 0 || c4.Delta != 3 {
		t.Fatalf("cancel: %+v", c4)
	}
	c5, _ := ApplyInquirySeats(InquiryCancelled, 3, c4.Reserved, c4.Seats, 12)
	if c5.Seats != 10 || c5.Delta != 0 {
		t.Fatalf("repeat cancel: %+v", c5)
	}
}

func TestApplyInquirySeatsLimits(t *testing.T) {
	if _, err := ApplyInquirySeats(InquiryBooked, 5, 0, 4, 12); err != ErrNotEnoughSeats {
		t.Fatalf("expected not enough seats, got %v", err)
	}
	// Ручне значення (організатор поставив 11 із 12) + повернення 3 — не більше місткості.
	c, _ := ApplyInquirySeats(InquiryCancelled, 3, 3, 11, 12)
	if c.Seats != 12 || c.Delta != 1 {
		t.Fatalf("cap: %+v", c)
	}
}

func TestManualSeats(t *testing.T) {
	cases := []struct {
		mode        string
		value, seat int
		want        int
		err         error
	}{
		{SeatsSet, 5, 10, 5, nil},
		{SeatsSet, -1, 10, 10, ErrSeatsRange},
		{SeatsSet, 13, 10, 10, ErrSeatsRange},
		{SeatsFull, 0, 10, 0, nil},
		{SeatsOffline, 2, 10, 8, nil},
		{SeatsOffline, 11, 10, 10, ErrNotEnoughSeats},
		{SeatsReturn, 5, 10, 12, nil},
		{"bogus", 1, 10, 10, ErrSeatsRange},
	}
	for _, c := range cases {
		got, err := ManualSeats(c.mode, c.value, c.seat, 12)
		if got != c.want || err != c.err {
			t.Fatalf("%s %d: got %d %v, want %d %v", c.mode, c.value, got, err, c.want, c.err)
		}
	}
}

func TestCanTransition(t *testing.T) {
	if !CanTransition(InquiryNew, InquiryBooked, RoleOrganizer) {
		t.Fatal("organizer confirms new")
	}
	if CanTransition(InquiryNew, InquiryBooked, RoleTourist) {
		t.Fatal("tourist cannot confirm")
	}
	if !CanTransition(InquiryBooked, InquiryCancelled, RoleTourist) {
		t.Fatal("tourist can cancel booked")
	}
	if CanTransition(InquiryCancelled, InquiryBooked, RoleOrganizer) {
		t.Fatal("cancelled is final for organizer")
	}
	if !CanTransition(InquiryCancelled, InquiryBooked, RoleAdmin) {
		t.Fatal("admin can reopen")
	}
	if CanTransition(InquiryNew, "bogus", RoleAdmin) {
		t.Fatal("invalid status")
	}
}

func TestOwnerState(t *testing.T) {
	if OwnerState(StatusPublished, 0) != "no_dates" || OwnerState(StatusPublished, 2) != "published" || OwnerState(StatusRejected, 1) != "rejected" {
		t.Fatal("owner state")
	}
}

func TestDateJSON(t *testing.T) {
	b, _ := json.Marshal(struct {
		D Date `json:"d"`
		Z Date `json:"z"`
	}{D: d("2026-12-05")})
	if string(b) != `{"d":"2026-12-05","z":null}` {
		t.Fatalf("json: %s", b)
	}
	var v struct {
		D Date `json:"d"`
	}
	if err := json.Unmarshal([]byte(`{"d":"2027-01-02"}`), &v); err != nil || v.D.String() != "2027-01-02" {
		t.Fatalf("unmarshal: %v %v", v, err)
	}
	if Today(time.Date(2026, 11, 29, 23, 30, 0, 0, time.UTC)).String() != "2026-11-30" {
		t.Fatal("kyiv today")
	}
}

func TestValidateForSubmit(t *testing.T) {
	f := validFields()
	errs := ValidateForSubmit(f)
	want := map[string]bool{"content.program": true, "content.start_city": true, "content.end_city": true, "content.price_includes": true,
		"content.price_excludes": true, "content.booking_terms": true, "content.gallery": true, "content.summary": true, "category_ids": true}
	for _, e := range errs {
		delete(want, e.Field)
	}
	if len(want) != 0 {
		t.Fatalf("missing submit errors: %v (%+v)", want, errs)
	}
	f.CategoryIDs = []int64{1}
	f.Content = Content{
		StartCity: "Львів", EndCity: "Львів", BookingTerms: "Передоплата 30%, решта на місці",
		Summary: "Короткий опис тура для картки каталогу",
		PriceIncludes: []string{"Проживання"}, PriceExcludes: []string{"Квитки"}, Gallery: []string{"a", "b", "c"},
		Program: []ProgramDay{{Day: 1, Description: "x"}, {Day: 2, Description: "y"}, {Day: 3, Description: "z"}},
	}
	if errs := ValidateForSubmit(f); len(errs) != 0 {
		t.Fatalf("complete card rejected: %+v", errs)
	}
	f.Content.Program[1].Description = " "
	if errs := ValidateForSubmit(f); len(errs) != 1 || errs[0].Field != "content.program" {
		t.Fatalf("empty day must fail: %+v", errs)
	}
}
