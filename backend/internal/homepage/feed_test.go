package homepage

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type feedErrors struct {
	mu    sync.Mutex
	names []string
}

func (e *feedErrors) add(source string, _ error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.names = append(e.names, source)
}

// fakeSources: кожна підбірка віддає limit карток із назвою джерела та країною.
func fakeSources() FeedSources {
	src := FeedSources{Collections: map[string]CollectionSource{}, Reviews: map[string]ReviewSource{}}
	for _, name := range sources {
		src.Collections[name] = func(_ context.Context, country string, limit int) ([]any, error) {
			return []any{fmt.Sprintf("%s %q %d", name, country, limit)}, nil
		}
	}
	for _, section := range []string{SectionGuides, SectionTransport, SectionServices} {
		src.Reviews[section] = func(context.Context, int) ([]FeedReview, error) { return nil, nil }
	}
	return src
}

func feedIDs(f Feed) (ids []string) {
	for _, c := range f.Collections {
		ids = append(ids, c.ID)
	}
	return ids
}

func TestLoadFeed_settingsAndVisibility(t *testing.T) {
	c := Default()
	tours := block[*Collection](t, c, "tours")
	tours.Country, tours.Limit = "poland", 5
	var errs feedErrors
	feed := c.LoadFeed(t.Context(), fakeSources(), errs.add)
	if got := feedIDs(feed); !slices.Equal(got, []string{"excursions", "tours", "routes", "specialists"}) {
		t.Fatalf("collections: %v", got)
	}
	if got := feed.Collections[1].Items; !reflect.DeepEqual(got, []any{`tours "poland" 5`}) {
		t.Fatalf("tours settings are ignored: %v", got)
	}
	if feed.Reviews == nil || feed.Reviews.Failed || feed.Reviews.Items == nil || len(errs.names) > 0 {
		t.Fatalf("reviews: %+v, errors: %v", feed.Reviews, errs.names)
	}

	// Закритий розділ ховає підбірку, навіть якщо в блоці вказано інший, і свої відгуки.
	for i, item := range block[*Tiles](t, c, "tiles").Items {
		if item.Section == SectionTransport {
			block[*Tiles](t, c, "tiles").Items[i].State = TileSoon
		}
	}
	block[*Collection](t, c, "routes").Section = SectionGuides
	src := fakeSources()
	src.Reviews[SectionTransport] = func(context.Context, int) ([]FeedReview, error) {
		t.Error("closed section was queried")
		return nil, nil
	}
	for i := range c.Blocks {
		if c.Blocks[i].ID == "excursions" {
			c.Blocks[i].Visible = false
		}
	}
	if got := feedIDs(c.LoadFeed(t.Context(), src, errs.add)); !slices.Equal(got, []string{"tours", "specialists"}) {
		t.Fatalf("closed and hidden blocks: %v", got)
	}

	for i := range c.Blocks {
		c.Blocks[i].Visible = false
	}
	if feed := c.LoadFeed(t.Context(), src, errs.add); feed.Reviews != nil || feed.Collections == nil || len(feed.Collections) != 0 {
		t.Fatalf("everything hidden: %+v", feed)
	}
}

func TestLoadFeed_sourceFailure(t *testing.T) {
	src := fakeSources()
	src.Collections[SourceTours] = func(context.Context, string, int) ([]any, error) { return []any{"частково"}, errors.New("db") }
	src.Collections[SourceRoutes] = func(context.Context, string, int) ([]any, error) { panic("boom") }
	src.Collections[SourceSpecialists] = func(context.Context, string, int) ([]any, error) { return nil, nil }
	src.Reviews[SectionGuides] = func(context.Context, int) ([]FeedReview, error) { return nil, errors.New("db") }
	src.Reviews[SectionServices] = func(context.Context, int) ([]FeedReview, error) {
		return []FeedReview{{ID: "services-1", Text: "Добре"}}, nil
	}
	var errs feedErrors
	feed := Default().LoadFeed(t.Context(), src, errs.add)
	for _, want := range []struct {
		id     string
		failed bool
		items  int
	}{{"excursions", false, 1}, {"tours", true, 0}, {"routes", true, 0}, {"specialists", false, 0}} {
		i := slices.IndexFunc(feed.Collections, func(c *FeedCollection) bool { return c.ID == want.id })
		if got := feed.Collections[i]; got.Failed != want.failed || len(got.Items) != want.items || got.Items == nil {
			t.Errorf("%s: %+v", want.id, got)
		}
	}
	if !feed.Reviews.Failed || len(feed.Reviews.Items) != 1 {
		t.Errorf("reviews: %+v", feed.Reviews)
	}
	slices.Sort(errs.names)
	if want := []string{"reviews: guides", "routes", "tours"}; !slices.Equal(errs.names, want) {
		t.Errorf("logged: %v, want %v", errs.names, want)
	}
}

func TestNewestReviews(t *testing.T) {
	day := func(n int) time.Time { return time.Date(2026, 1, n, 0, 0, 0, 0, time.UTC) }
	review := func(section string, id, author int64, at time.Time, text string) FeedReview {
		return FeedReview{ID: fmt.Sprintf("%s-%d", section, id), Section: section, RecordID: id, AuthorID: author, CreatedAt: at, Text: text}
	}
	all := []FeedReview{
		review(SectionGuides, 1, 1, day(1), "старий"),
		review(SectionServices, 7, 2, day(3), "Однаковий  текст"),
		review(SectionTransport, 5, 3, day(4), "рівна дата"),
		review(SectionTransport, 9, 2, day(2), "Однаковий текст"), // дубль того самого автора
		review(SectionGuides, 8, 4, day(4), "рівна дата"),         // інший автор — не дубль
	}
	for limit, want := range map[int]string{
		1:  "guides-8",
		3:  "guides-8 transport-5 services-7",
		10: "guides-8 transport-5 services-7 guides-1",
	} {
		var got []string
		for _, r := range newestReviews(slices.Clone(all), limit) {
			got = append(got, r.ID)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("limit %d: %v, want %s", limit, got, want)
		}
	}
	if got := newestReviews(nil, 3); got == nil || len(got) != 0 {
		t.Errorf("empty: %v", got)
	}
}

func TestClean_collectionCountry(t *testing.T) {
	c := Default()
	d := block[*Collection](t, c, "routes")
	d.Country = " poland "
	if errs := c.Clean(); len(errs) > 0 || d.Country != "poland" {
		t.Fatalf("country %q: %v", d.Country, errs)
	}
	d.Country = "Польща"
	if errs := c.Clean(); !hasError(errs, "routes", "", "country", "invalid") {
		t.Fatalf("bad country accepted: %v", errs)
	}
}
