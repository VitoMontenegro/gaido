package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/vitomonte/experts-tourister/internal/apperrors"
	"github.com/vitomonte/experts-tourister/internal/auth"
	"github.com/vitomonte/experts-tourister/internal/auth/oauth"
	redisclient "github.com/vitomonte/experts-tourister/internal/cache/redis"
	"github.com/vitomonte/experts-tourister/internal/config"
	"github.com/vitomonte/experts-tourister/internal/homepage"
	"github.com/vitomonte/experts-tourister/internal/http/response"
	"github.com/vitomonte/experts-tourister/internal/media"
	"github.com/vitomonte/experts-tourister/internal/rbac"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/service/aiwriter"
	"github.com/vitomonte/experts-tourister/internal/service/billing"
	excsvc "github.com/vitomonte/experts-tourister/internal/service/excursion"
	guidesvc "github.com/vitomonte/experts-tourister/internal/service/guide"
	mailsvc "github.com/vitomonte/experts-tourister/internal/service/mail"
	reviewsvc "github.com/vitomonte/experts-tourister/internal/service/review"
	tgsvc "github.com/vitomonte/experts-tourister/internal/service/telegram"
	"github.com/vitomonte/experts-tourister/internal/service/turnstile"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

type Handlers struct {
	Cfg               config.Config
	Log               *slog.Logger
	DB                *postgres.DB
	Redis             *redisclient.Clients
	JWT               *auth.JWTService
	Enforcer          *rbac.Enforcer
	Users             *postgres.UserRepo
	Guides            *postgres.GuideRepo
	Geo               *postgres.GeoRepo
	Subs              *postgres.SubscriptionRepo
	Payments          *postgres.PaymentRepo
	Exc               *postgres.ExcursionRepo
	Reviews           *postgres.ReviewRepo
	Favs              *postgres.FavoriteRepo
	Notif             *postgres.NotificationRepo
	WizardEvents      *postgres.WizardEventsRepo
	Settings          *postgres.SettingsRepo
	Audit             *postgres.AuditRepo
	Calendar          *postgres.CalendarRepo
	Featured          *postgres.FeaturedPlacementRepo
	Articles          *postgres.ArticleRepo
	Forums            *postgres.ForumRepo
	PlacePages        *postgres.PlacePageRepo
	Admin             *postgres.AdminRepo
	Billing           *billing.Service
	ExcSvc            *excsvc.Service
	ReviewSvc         *reviewsvc.Service
	GuideSvc          *guidesvc.Service
	Media             *media.Storage
	Telegram          *tgsvc.Service
	CookieConsents    *postgres.CookieConsentRepo
	Providers         *postgres.ProviderRepo
	Businesses        *postgres.BusinessRepo
	Transport         *postgres.TransportRepo
	Carriers          *postgres.CarrierRepo
	TransportBookings *postgres.TransportBookingRepo
	TransportReviews  *postgres.TransportReviewRepo
	ServiceReviews    *postgres.ServiceReviewRepo
	Jobs              *postgres.JobRepo
	Classifieds       *postgres.ClassifiedRepo
	Looking           *postgres.LookingRepo
	EmailTokens       *postgres.EmailTokenRepo
	Mail              *mailsvc.Service
	Inquiries         *postgres.InquiryRepo
	Identities        *postgres.UserIdentityRepo
	SlugAliases       *postgres.ProfileSlugAliasRepo
	OAuth             *oauth.Store
	AIWriter          *aiwriter.Service
	Turnstile         *turnstile.Service
	// Tours — багатоденні тури, організатори, заїзди, заявки.
	Tours *tour.Repo
	// HomePage — зміст головної порталу: чернетка й опубліковані версії.
	HomePage *homepage.Repo
}

// serverError пише збій у журнал і відповідає 500. Запит, який скасував сам відвідувач
// (закрив сторінку, змінив фільтр), збоєм не є: 499, як у nginx, без запису ERROR.
func (h *Handlers) serverError(w http.ResponseWriter, r *http.Request, msg string, err error, attrs ...any) {
	if errors.Is(err, context.Canceled) && r.Context().Err() != nil {
		response.Error(w, r, apperrors.ErrClientClosed)
		return
	}
	h.Log.Error(msg, append(attrs, "error", err)...)
	response.Error(w, r, apperrors.ErrInternal)
}
