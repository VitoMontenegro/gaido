package app

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/vitomonte/experts-tourister/internal/auth"
	"github.com/vitomonte/experts-tourister/internal/auth/oauth"
	redisclient "github.com/vitomonte/experts-tourister/internal/cache/redis"
	"github.com/vitomonte/experts-tourister/internal/config"
	"github.com/vitomonte/experts-tourister/internal/domain"
	"github.com/vitomonte/experts-tourister/internal/homepage"
	httpx "github.com/vitomonte/experts-tourister/internal/http"
	"github.com/vitomonte/experts-tourister/internal/http/handlers"
	"github.com/vitomonte/experts-tourister/internal/media"
	"github.com/vitomonte/experts-tourister/internal/rbac"
	"github.com/vitomonte/experts-tourister/internal/repo/postgres"
	"github.com/vitomonte/experts-tourister/internal/seed"
	"github.com/vitomonte/experts-tourister/internal/service/aiwriter"
	"github.com/vitomonte/experts-tourister/internal/service/billing"
	excsvc "github.com/vitomonte/experts-tourister/internal/service/excursion"
	"github.com/vitomonte/experts-tourister/internal/service/expiry"
	guidesvc "github.com/vitomonte/experts-tourister/internal/service/guide"
	mailsvc "github.com/vitomonte/experts-tourister/internal/service/mail"
	reviewsvc "github.com/vitomonte/experts-tourister/internal/service/review"
	tgsvc "github.com/vitomonte/experts-tourister/internal/service/telegram"
	"github.com/vitomonte/experts-tourister/internal/service/turnstile"
	"github.com/vitomonte/experts-tourister/internal/tour"
)

type App struct {
	cfg      config.Config
	log      *slog.Logger
	db       *postgres.DB
	redis    *redisclient.Clients
	handlers *handlers.Handlers
	billing  *billing.Service

	expireCancel context.CancelFunc
	expireWG     sync.WaitGroup
}

func New(ctx context.Context, cfg config.Config, log *slog.Logger) (*App, error) {
	db, err := postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	rdb, err := redisclient.Connect(ctx, cfg.RedisURL, cfg.RedisSessionURL, cfg.RedisSignalURL)
	if err != nil {
		db.Close()
		return nil, err
	}
	enforcer, err := rbac.New()
	if err != nil {
		db.Close()
		rdb.Close()
		return nil, err
	}
	store, err := media.NewStorage(cfg.MediaStoragePath)
	if err != nil {
		db.Close()
		rdb.Close()
		return nil, err
	}

	h := &handlers.Handlers{
		Cfg:               cfg,
		Log:               log,
		DB:                db,
		Redis:             rdb,
		JWT:               auth.NewJWTService(cfg.JWTAccessSecret, cfg.JWTRefreshSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL),
		Enforcer:          enforcer,
		Users:             postgres.NewUserRepo(db),
		Guides:            postgres.NewGuideRepo(db),
		Geo:               postgres.NewGeoRepo(db),
		Subs:              postgres.NewSubscriptionRepo(db),
		Payments:          postgres.NewPaymentRepo(db),
		Exc:               postgres.NewExcursionRepo(db),
		Reviews:           postgres.NewReviewRepo(db),
		Favs:              postgres.NewFavoriteRepo(db),
		Notif:             postgres.NewNotificationRepo(db),
		WizardEvents:      postgres.NewWizardEventsRepo(db),
		Settings:          postgres.NewSettingsRepo(db),
		Audit:             postgres.NewAuditRepo(db),
		Calendar:          postgres.NewCalendarRepo(db),
		Featured:          postgres.NewFeaturedPlacementRepo(db),
		Articles:          postgres.NewArticleRepo(db),
		Forums:            postgres.NewForumRepo(db),
		PlacePages:        postgres.NewPlacePageRepo(db),
		Admin:             postgres.NewAdminRepo(db),
		CookieConsents:    postgres.NewCookieConsentRepo(db),
		Media:             store,
		Providers:         postgres.NewProviderRepo(db),
		Businesses:        postgres.NewBusinessRepo(db),
		Transport:         postgres.NewTransportRepo(db),
		Carriers:          postgres.NewCarrierRepo(db),
		TransportBookings: postgres.NewTransportBookingRepo(db),
		TransportReviews:  postgres.NewTransportReviewRepo(db),
		ServiceReviews:    postgres.NewServiceReviewRepo(db),
		Jobs:              postgres.NewJobRepo(db),
		Classifieds:       postgres.NewClassifiedRepo(db),
		Looking:           postgres.NewLookingRepo(db),
		EmailTokens:       postgres.NewEmailTokenRepo(db),
		Inquiries:         postgres.NewInquiryRepo(db),
		Identities:        postgres.NewUserIdentityRepo(db),
		SlugAliases:       postgres.NewProfileSlugAliasRepo(db),
		OAuth:             oauth.NewStore(rdb.Session),
		Tours:             tour.NewRepo(db.Pool),
		HomePage:          homepage.NewRepo(db.Pool),
	}
	h.Mail = mailsvc.NewService(h.Settings)
	h.AIWriter = aiwriter.New(aiwriter.Options{
		APIKey:  cfg.AIAPIKey,
		BaseURL: cfg.AIBaseURL,
		Model:   cfg.AIModel,
		SiteURL: cfg.PublicBaseURL,
		AppName: "Gaido",
	})
	h.Turnstile = turnstile.New(turnstile.Options{SecretKey: cfg.TurnstileSecretKey, VerifyURL: cfg.TurnstileVerifyURL})
	if !h.Turnstile.Enabled() && !cfg.IsDevelopment() {
		log.Warn("turnstile disabled: TURNSTILE_SECRET_KEY is empty, public forms have no captcha")
	}
	billingSvc := &billing.Service{
		DB: db, Guides: h.Guides, Subs: h.Subs, Payments: h.Payments,
		Featured: h.Featured, Exc: h.Exc, Settings: h.Settings, Audit: h.Audit,
		Notify: h.CreateNotification,
	}
	h.Billing = billingSvc
	h.ExcSvc = &excsvc.Service{Exc: h.Exc, Settings: h.Settings, Dates: h.Exc}
	h.ReviewSvc = &reviewsvc.Service{Reviews: h.Reviews, Exc: h.Exc, Settings: h.Settings}
	h.GuideSvc = &guidesvc.Service{Guides: h.Guides, Exc: h.Exc, Settings: h.Settings}
	h.Telegram = tgsvc.NewService(cfg, log, db)

	h.SyncCatalogFillingMode(ctx)

	a := &App{cfg: cfg, log: log, db: db, redis: rdb, handlers: h, billing: billingSvc}
	a.startBackgroundJobs()
	return a, nil
}

func (a *App) startBackgroundJobs() {
	ctx, cancel := context.WithCancel(context.Background())
	a.expireCancel = cancel
	a.startExpirationLoop(ctx)
	a.startUnreadInquiryMailLoop(ctx)
	a.startTransportNoticeMailLoop(ctx)
	// Тести запускають прохід самі, з підставною поштою: цикл надіслав би справжні листи.
	if a.cfg.AppEnv != "test" {
		a.startListingExpiryLoop(ctx)
		a.startCarrierDocumentPurgeLoop(ctx)
	}
}

const listingExpiryStartDelay = 30 * time.Second

// startListingExpiryLoop нагадує про завершення терміну вакансій і оголошень та архівує прострочені.
func (a *App) startListingExpiryLoop(ctx context.Context) {
	h := a.handlers
	svc := &expiry.Service{
		Log: a.log,
		Kinds: []expiry.Kind{{
			Name: "jobs", Claim: h.Jobs.ClaimExpiryReminder, Archive: h.Jobs.ArchiveExpired,
			Letter: func(m domain.ExpiryReminder) mailsvc.Letter {
				return mailsvc.JobExpiringLetter(a.cfg.PublicBaseURL, m.FirstName, m.Title, m.ExpiresAt)
			},
		}, {
			Name: "classifieds", Claim: h.Classifieds.ClaimExpiryReminder, Archive: h.Classifieds.ArchiveExpired,
			Letter: func(m domain.ExpiryReminder) mailsvc.Letter {
				return mailsvc.ClassifiedExpiringLetter(a.cfg.PublicBaseURL, m.FirstName, m.Title, m.ExpiresAt)
			},
		}},
		Notified: func(ctx context.Context, userID int64) {
			_ = a.redis.Signal.Publish(ctx, "notifications:"+strconv.FormatInt(userID, 10), "1").Err()
		},
		SendMail: func(ctx context.Context, to string, l mailsvc.Letter) error {
			return h.Mail.SendHTML(ctx, to, l.Subject, l.Text, l.HTML)
		},
	}
	a.expireWG.Add(1)
	go func() {
		defer a.expireWG.Done()
		// Короткі команди (cmd/seed) закривають застосунок за секунди: перший прохід
		// чекає, щоб вони не позначили вакансію нагаданою, не встигнувши надіслати лист.
		timer := time.NewTimer(listingExpiryStartDelay)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
			svc.Run(ctx)
			timer.Reset(5 * time.Minute)
		}
	}()
}

func (a *App) startExpirationLoop(ctx context.Context) {
	a.expireWG.Add(1)
	go func() {
		defer a.expireWG.Done()
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		run := func() {
			n, err := a.billing.ExpireStale(ctx)
			if err != nil {
				a.log.Warn("subscription expiration job failed", "error", err)
				return
			}
			if n > 0 {
				a.log.Info("subscription expiration job", "updated", n)
			}
		}
		run()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
}

func (a *App) startUnreadInquiryMailLoop(ctx context.Context) {
	a.expireWG.Add(1)
	go func() {
		defer a.expireWG.Done()
		ticker := time.NewTicker(45 * time.Second)
		defer ticker.Stop()
		run := func() {
			n, err := a.handlers.NotifyUnreadInquiryMails(ctx)
			if err != nil {
				a.log.Warn("inquiry unread mail job failed", "error", err)
				return
			}
			if n > 0 {
				a.log.Info("inquiry unread mail job", "sent", n)
			}
		}
		run()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
}

func (a *App) startTransportNoticeMailLoop(ctx context.Context) {
	a.expireWG.Add(1)
	go func() {
		defer a.expireWG.Done()
		ticker := time.NewTicker(45 * time.Second)
		defer ticker.Stop()
		run := func() {
			n, err := a.handlers.SendTransportNoticeMails(ctx)
			if err != nil {
				a.log.Warn("transport notice mail job failed", "error", err)
				return
			}
			if n > 0 {
				a.log.Info("transport notice mail job", "sent", n)
			}
		}
		run()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
}

// startCarrierDocumentPurgeLoop повторює невдале видалення файлів і прибирає обірвані завантаження.
func (a *App) startCarrierDocumentPurgeLoop(ctx context.Context) {
	a.expireWG.Add(1)
	go func() {
		defer a.expireWG.Done()
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			if n, err := a.handlers.PurgeCarrierDocumentFiles(ctx); err != nil && ctx.Err() == nil {
				a.log.Warn("carrier document purge job failed", "error", err)
			} else if n > 0 {
				a.log.Info("carrier document purge job", "removed", n)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

// RunDemoSeed loads reference + demo data. For local/CI only — never called on API startup.
func (a *App) RunDemoSeed(ctx context.Context) error {
	seeder := &seed.Seeder{DB: a.db, Users: a.handlers.Users, Geo: a.handlers.Geo, Guides: a.handlers.Guides, Providers: a.handlers.Providers}
	return seeder.Run(ctx)
}

// RunToursDemoSeed — 40 демо-турів для локального тестування (reset=true — перестворити).
func (a *App) RunToursDemoSeed(ctx context.Context, reset bool) error {
	seeder := &seed.Seeder{DB: a.db, Users: a.handlers.Users, Geo: a.handlers.Geo, Guides: a.handlers.Guides, Providers: a.handlers.Providers}
	return seeder.RunToursDemo(ctx, reset)
}

// CleanToursDemoSeed видаляє лише демо-тури (мітка #demo-seed, e-mail @tours.demo.gaido).
func (a *App) CleanToursDemoSeed(ctx context.Context) error {
	seeder := &seed.Seeder{DB: a.db, Users: a.handlers.Users, Geo: a.handlers.Geo, Guides: a.handlers.Guides, Providers: a.handlers.Providers}
	return seeder.CleanToursDemo(ctx)
}

// RunServicesDemoSeed — 8 демо-бізнесів каталогу /servis/ (reset=true — перестворити).
func (a *App) RunServicesDemoSeed(ctx context.Context, reset bool) error {
	seeder := &seed.Seeder{DB: a.db, Users: a.handlers.Users, Geo: a.handlers.Geo, Guides: a.handlers.Guides, Providers: a.handlers.Providers, Media: a.handlers.Media}
	return seeder.RunServicesDemo(ctx, reset)
}

// CleanServicesDemoSeed видаляє лише демо-бізнеси (логін biz-demo-%, e-mail demo-%@example.com).
func (a *App) CleanServicesDemoSeed(ctx context.Context) error {
	seeder := &seed.Seeder{DB: a.db, Users: a.handlers.Users, Geo: a.handlers.Geo, Guides: a.handlers.Guides, Providers: a.handlers.Providers, Media: a.handlers.Media}
	return seeder.CleanServicesDemo(ctx)
}

// RunReferenceSeed loads geo, plans, categories and service catalog only.
func (a *App) RunReferenceSeed(ctx context.Context) error {
	seeder := &seed.Seeder{DB: a.db, Users: a.handlers.Users, Geo: a.handlers.Geo, Guides: a.handlers.Guides, Providers: a.handlers.Providers}
	return seeder.RunReference(ctx)
}

func (a *App) Close() {
	if a.expireCancel != nil {
		a.expireCancel()
		a.expireWG.Wait()
	}
	a.db.Close()
	a.redis.Close()
}

func (a *App) Router() http.Handler {
	return httpx.NewRouter(a.cfg, a.log, a.handlers)
}
