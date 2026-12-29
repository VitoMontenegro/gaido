package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/vitomonte/experts-tourister/internal/homepage"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/service/identity"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

// GetHomeFeed — GET /home/feed: записи підбірок і відгуків для опублікованої головної.
func (h *Handlers) GetHomeFeed(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	content, _, err := h.LoadPublishedHome(ctx)
	if err != nil {
		h.serverError(w, r, "home feed load failed", err)
		return
	}
	h.writeHomeJSON(w, r, h.loadHomeFeed(ctx, content))
}

// AdminGetHomeFeed — GET /admin/home/feed: та сама стрічка, але за чернеткою, для передперегляду.
func (h *Handlers) AdminGetHomeFeed(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	v, err := h.HomePage.Current(ctx)
	if err != nil {
		h.serverError(w, r, "home draft feed load failed", err)
		return
	}
	content := homepage.Default()
	if v != nil {
		content = v.Content
	}
	w.Header().Set("Cache-Control", "no-store")
	response.JSON(w, r, http.StatusOK, h.loadHomeFeed(ctx, content))
}

func (h *Handlers) loadHomeFeed(ctx context.Context, content homepage.Content) homepage.Feed {
	return content.LoadFeed(ctx, h.homeFeedSources(), func(source string, err error) {
		// Відвідувач закрив сторінку — це не збій.
		if errors.Is(err, context.Canceled) && ctx.Err() != nil {
			return
		}
		h.Log.Error("home feed source failed", "source", source, "error", err)
	})
}

func (h *Handlers) homeFeedSources() homepage.FeedSources {
	repo := postgres.NewHomeFeedRepo(h.DB)
	return homepage.FeedSources{
		Collections: map[string]homepage.CollectionSource{
			homepage.SourceExcursions:  h.homeExcursions,
			homepage.SourceTours:       h.homeTours,
			homepage.SourceSpecialists: h.homeSpecialists,
			homepage.SourceRoutes: func(ctx context.Context, country string, limit int) ([]any, error) {
				items, err := repo.NewestRoutes(ctx, country, limit)
				return homeCards(items, homeRouteCard), err
			},
		},
		Reviews: map[string]homepage.ReviewSource{
			homepage.SectionGuides:    homeReviews(homepage.SectionGuides, repo.GuideReviews),
			homepage.SectionTransport: homeReviews(homepage.SectionTransport, repo.TransportReviews),
			homepage.SectionServices:  homeReviews(homepage.SectionServices, repo.ServiceReviews),
		},
	}
}

func homeCards[T, C any](items []T, card func(T) C) []any {
	out := make([]any, 0, len(items))
	for _, item := range items {
		out = append(out, card(item))
	}
	return out
}

func (h *Handlers) homeExcursions(ctx context.Context, country string, limit int) ([]any, error) {
	items, err := h.Exc.ListPublicEnrichedNewest(ctx, country, limit)
	out := make([]any, 0, len(items))
	for _, e := range items {
		out = append(out, homepage.ExcursionCard{
			ID: e.ID, URL: "/svit/excursion/" + url.PathEscape(e.Slug), Title: e.Title, ImageURL: e.CoverImageURL,
			Place: homePlace(e.CityName, e.CountryName), DurationMinutes: e.DurationMinutes, Price: homePrice(e.PriceFrom, e.Currency),
		})
	}
	return out, err
}

func (h *Handlers) homeTours(ctx context.Context, country string, limit int) ([]any, error) {
	items, _, err := h.Tours.ListPublic(ctx, tour.PublicQuery{CountrySlug: country, ActiveOwner: true, Sort: "new", Limit: limit})
	return homeCards(items, homeTourCard), err
}

func homeTourCard(t *tour.Tour) homepage.TourCard {
	countries := make([]string, 0, len(t.Countries))
	for _, c := range t.Countries {
		countries = append(countries, c.Name)
	}
	return homepage.TourCard{
		ID: t.ID, URL: "/svit/tour/" + url.PathEscape(t.Slug), Title: t.Title, ImageURL: t.CoverImageURL,
		Place:        firstNonEmptyStr(homePlace(countries...), t.Destination),
		DurationDays: t.DurationDays, Price: homePrice(t.Price, t.Currency),
	}
}

func (h *Handlers) homeSpecialists(ctx context.Context, country string, limit int) ([]any, error) {
	items, _, err := h.Businesses.ListBusinesses(ctx, postgres.BusinessParams{CountrySlug: country, Sort: postgres.BusinessSortNew, Limit: limit})
	out := make([]any, 0, len(items))
	for _, b := range items {
		out = append(out, homepage.SpecialistCard{
			ID: b.ID, URL: "/servis/provider/" + url.PathEscape(b.Slug), Name: b.Name, Specialization: b.Category.Name,
			ImageURL: b.CoverURL, Place: homePlace(b.CityName, b.CountryName),
		})
	}
	return out, err
}

// homeVehicleLabels — ті самі назви, що й у vehicleTypeNames на /vezu.
var homeVehicleLabels = map[string]string{
	"bus": "Автобус", "minibus": "Мікроавтобус", "minivan": "Мінівен", "car": "Легковий автомобіль",
}

func homeRouteCard(r postgres.HomeRoute) homepage.RouteCard {
	return homepage.RouteCard{
		ID: r.RideID, URL: "/vezu/rides/" + strconv.FormatInt(r.RideID, 10), Title: r.From + " → " + r.To,
		From: r.From, To: r.To, Carrier: r.Carrier, VehicleType: r.VehicleType, VehicleLabel: homeVehicleLabels[r.VehicleType],
	}
}

func homePlace(parts ...string) string {
	kept := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, ", ")
}

// homePrice повертає nil, коли ціни немає.
func homePrice(amount float64, currency string) *homepage.FeedPrice {
	if amount <= 0 {
		return nil
	}
	return &homepage.FeedPrice{Amount: amount, Currency: currency}
}

func homeReviews(section string, load func(context.Context, int) ([]postgres.HomeReview, error)) homepage.ReviewSource {
	return func(ctx context.Context, limit int) ([]homepage.FeedReview, error) {
		items, err := load(ctx, limit)
		out := make([]homepage.FeedReview, 0, len(items))
		for _, rv := range items {
			out = append(out, homepage.FeedReview{
				ID:      section + "-" + strconv.FormatInt(rv.ID, 10),
				Section: section, SectionLabel: homeReviewLabel(section, rv.IsTour), AuthorName: homeAuthorName(section, rv.FirstName, rv.LastName),
				Rating: rv.Rating, Text: rv.Text, CreatedAt: rv.CreatedAt, RecordID: rv.ID, AuthorID: rv.AuthorID,
			})
		}
		return out, err
	}
}

func homeReviewLabel(section string, isTour bool) string {
	switch {
	case isTour:
		return "Тури"
	case section == homepage.SectionGuides:
		return "Екскурсії"
	case section == homepage.SectionTransport:
		return "Перевезення"
	default:
		return "Сервіси за кордоном"
	}
}

// homeAuthorName — «Олег П.». Пошта й телефон, вписані в поле імені, відкидаються.
func homeAuthorName(section, first, last string) string {
	first, last = withoutContacts(first), withoutContacts(last)
	if first == "" && last == "" && section == homepage.SectionGuides {
		return "Мандрівник" // запасний підпис AuthorName — «Пасажир»
	}
	name, _ := identity.AuthorName(first, last)
	return name
}

// withoutContacts прибирає слова, яких не буває в імені: з цифрами, «@» або «/».
func withoutContacts(s string) string {
	return strings.Join(slices.DeleteFunc(strings.Fields(s), func(word string) bool {
		return strings.ContainsAny(word, "0123456789@/")
	}), " ")
}
