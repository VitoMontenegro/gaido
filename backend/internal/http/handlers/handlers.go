package handlers

import (
	"log/slog"

	"github.com/vitomonte/experts-tourister/internal/auth"
	"github.com/vitomonte/experts-tourister/internal/auth/oauth"
	redisclient "github.com/vitomonte/experts-tourister/internal/cache/redis"
	"github.com/vitomonte/experts-tourister/internal/config"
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
	Jobs              *postgres.JobRepo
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
}
