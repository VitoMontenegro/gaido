package homepage

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// feedTimeout обмежує одне джерело, щоб повільний запит не затримував усю стрічку.
const feedTimeout = 5 * time.Second

// Feed — записи для блоків підбірок і відгуків. Порожні items без failed означають «записів немає».
type Feed struct {
	Collections []*FeedCollection `json:"collections"`
	// Reviews дорівнює nil, коли блок відгуків приховано.
	Reviews *FeedReviews `json:"reviews"`
}

type FeedCollection struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	// Failed — джерело не відповіло; подробиці в журналі сервера.
	Failed bool  `json:"failed"`
	Items  []any `json:"items"`
}

type FeedReviews struct {
	ID string `json:"id"`
	// Failed — не відповіло хоча б одне джерело; в items відгуки з решти.
	Failed bool         `json:"failed"`
	Items  []FeedReview `json:"items"`
}

type FeedPrice struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

type ExcursionCard struct {
	ID              int64      `json:"id"`
	URL             string     `json:"url"`
	Title           string     `json:"title"`
	ImageURL        string     `json:"image_url"`
	Place           string     `json:"place"`
	DurationMinutes int        `json:"duration_minutes"`
	Price           *FeedPrice `json:"price"`
}

type TourCard struct {
	ID           int64      `json:"id"`
	URL          string     `json:"url"`
	Title        string     `json:"title"`
	ImageURL     string     `json:"image_url"`
	Place        string     `json:"place"`
	DurationDays int        `json:"duration_days"`
	Price        *FeedPrice `json:"price"`
}

type RouteCard struct {
	ID      int64  `json:"id"`
	URL     string `json:"url"`
	Title   string `json:"title"`
	From    string `json:"from"`
	To      string `json:"to"`
	Carrier string `json:"carrier"`
	// VehicleType — код для іконки; порожньо, якщо перевізник не вказав автомобіль.
	VehicleType  string `json:"vehicle_type"`
	VehicleLabel string `json:"vehicle_label"`
}

type SpecialistCard struct {
	ID             int64  `json:"id"`
	URL            string `json:"url"`
	Name           string `json:"name"`
	Specialization string `json:"specialization"`
	ImageURL       string `json:"image_url"`
	Place          string `json:"place"`
}

type FeedReview struct {
	// ID унікальний серед усіх джерел: «services-12».
	ID           string    `json:"id"`
	Section      string    `json:"section"`
	SectionLabel string    `json:"section_label"`
	AuthorName   string    `json:"author_name"`
	Rating       int       `json:"rating"`
	Text         string    `json:"text"`
	CreatedAt    time.Time `json:"created_at"`

	// Потрібні для порядку й пошуку дублів, назовні не віддаються.
	RecordID int64 `json:"-"`
	AuthorID int64 `json:"-"`
}

type (
	// CollectionSource повертає до limit карток, від нових до старих. country — slug або порожньо.
	CollectionSource func(ctx context.Context, country string, limit int) ([]any, error)
	// ReviewSource повертає до limit відгуків одного розділу, від нових до старих, без дублів.
	ReviewSource func(ctx context.Context, limit int) ([]FeedReview, error)
)

type FeedSources struct {
	Collections map[string]CollectionSource // за джерелом підбірки
	Reviews     map[string]ReviewSource     // за розділом
}

// LoadFeed наповнює видимі блоки. Відмова одного джерела передається в onError і не зупиняє решту.
// onError викликається з різних горутин.
func (c Content) LoadFeed(ctx context.Context, src FeedSources, onError func(source string, err error)) Feed {
	feed := Feed{Collections: []*FeedCollection{}}
	closed := c.closedSections()
	var wg sync.WaitGroup
	var mu sync.Mutex // захищає reviews і feed.Reviews.Failed
	var reviews []FeedReview
	reviewLimit := 0

	for _, b := range c.Public().Blocks {
		switch d := b.Data.(type) {
		case *Collection:
			out := &FeedCollection{ID: b.ID, Source: d.Source, Items: []any{}}
			feed.Collections = append(feed.Collections, out)
			load := src.Collections[d.Source]
			wg.Go(func() {
				items, err := loadSource(ctx, func(ctx context.Context) ([]any, error) { return load(ctx, d.Country, d.Limit) })
				if err != nil {
					out.Failed = true
					onError(d.Source, err)
					return
				}
				out.Items = append(out.Items, items...)
			})
		case *Reviews:
			feed.Reviews, reviewLimit = &FeedReviews{ID: b.ID}, d.Limit
			for section, load := range src.Reviews {
				if closed[section] {
					continue
				}
				wg.Go(func() {
					items, err := loadSource(ctx, func(ctx context.Context) ([]FeedReview, error) { return load(ctx, d.Limit) })
					if err != nil {
						onError("reviews: "+section, err)
					}
					mu.Lock()
					defer mu.Unlock()
					if err != nil {
						feed.Reviews.Failed = true
						return
					}
					reviews = append(reviews, items...)
				})
			}
		}
	}
	wg.Wait()
	if feed.Reviews != nil {
		feed.Reviews.Items = newestReviews(reviews, reviewLimit)
	}
	return feed
}

// loadSource перетворює паніку на помилку: у горутині вона зупинила б увесь сервер.
func loadSource[T any](ctx context.Context, load func(context.Context) (T, error)) (out T, err error) {
	ctx, cancel := context.WithTimeout(ctx, feedTimeout)
	defer cancel()
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	return load(ctx)
}

// newestReviews зводить відгуки в один список. Однаковий текст того самого автора — дубль, лишається найновіший.
func newestReviews(all []FeedReview, limit int) []FeedReview {
	slices.SortFunc(all, func(a, b FeedReview) int {
		return cmp.Or(b.CreatedAt.Compare(a.CreatedAt), cmp.Compare(b.RecordID, a.RecordID), cmp.Compare(a.Section, b.Section))
	})
	type key struct {
		author int64
		text   string
	}
	seen := map[key]bool{}
	out := []FeedReview{}
	for _, r := range all {
		k := key{r.AuthorID, strings.Join(strings.Fields(r.Text), " ")}
		if len(out) == limit {
			break
		}
		if !seen[k] {
			seen[k] = true
			out = append(out, r)
		}
	}
	return out
}
