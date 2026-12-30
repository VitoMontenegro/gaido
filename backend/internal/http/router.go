package httpx

import (
	"net/http"
	"strings"
	"time"

	"log/slog"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/vitomonte/experts-tourister/internal/config"
	"github.com/vitomonte/experts-tourister/internal/http/handlers"
	"github.com/vitomonte/experts-tourister/internal/http/middleware"
	"github.com/vitomonte/experts-tourister/internal/http/response"
)

func NewRouter(cfg config.Config, log *slog.Logger, h *handlers.Handlers) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.Recoverer)
	r.Use(sectionTrailingSlashRedirectMiddleware)
	r.Use(legacySectionRedirectMiddleware)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger(log))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSOrigins,
		AllowedMethods:   []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID", middleware.ActAsGuideHeader},
		AllowCredentials: true,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, r, 200, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", h.Ready)
	getHead(r, "/robots.txt", h.RobotsTxt)
	getHead(r, "/sitemap.xml", h.SitemapXML)

	r.Route("/api/v1", func(api chi.Router) {
		registerLimit := middleware.AuthRateLimit(5, time.Minute, cfg.TrustProxy)
		// Every full page load refreshes the session. Guests have no cookie and never reach the database.
		refreshLimit := middleware.OnlyWithCookie("refresh_token", middleware.AuthRateLimit(120, time.Minute, cfg.TrustProxy))
		oauthLimit := middleware.AuthRateLimit(30, time.Minute, cfg.TrustProxy)
		api.With(registerLimit).Post("/auth/register", h.Register)
		api.With(registerLimit).Post("/auth/register/resend", h.ResendRegister)
		api.Get("/auth/register/confirm", h.ConfirmRegister)
		api.With(registerLimit).Post("/auth/forgot-password", h.ForgotPassword)
		api.With(registerLimit).Post("/auth/reset-password", h.ResetPassword)
		api.Post("/auth/login", h.Login)
		api.With(refreshLimit).Post("/auth/refresh", h.Refresh)
		api.Post("/auth/logout", h.Logout)
		api.Get("/auth/oauth/providers", h.ListOAuthProviders)
		api.With(oauthLimit, middleware.OptionalAuth(h.JWT, h.Users, h.Guides)).Get("/auth/oauth/{provider}/start", h.OAuthStart)
		// Callback is a one-shot Google redirect. Rate-limiting it shows a JSON
		// error in the browser tab and burns the OAuth code.
		api.Get("/auth/oauth/{provider}/callback", h.OAuthCallback)
		api.With(oauthLimit).Post("/auth/oauth/complete", h.OAuthCompleteEmail)
		api.Get("/auth/oauth/complete", h.OAuthCompleteConfirm)
		api.Post("/auth/oauth/facebook/deletion", h.FacebookDataDeletion)

		api.Get("/geo/countries", h.ListCountries)
		api.Get("/geo/countries/{country}/cities", h.ListCitiesByCountry)
		api.Get("/geo/cities", h.ListCities)
		api.Get("/geo/cities/id/{id}", h.GetCityByID)
		api.Get("/geo/cities/{slug}", h.GetCity)
		api.Get("/geo/reverse", h.GeoReverse)
		api.Get("/geo/search", h.GeoSearch)
		api.Get("/geo/address", h.GeoAddress)
		api.Get("/geo/nearby-cities", h.GeoNearbyCities)
		api.Get("/geo/countries/{country}/regions", h.ListRegions)
		api.Get("/map/points", h.ListMapPoints)

		api.Get("/discover", h.ListDiscover)
		api.Get("/discover/map-points", h.ListDiscoverMapPoints)
		api.Get("/businesses", h.ListBusinesses)
		api.Get("/businesses/map-points", h.ListBusinessMapPoints)
		api.Get("/categories", h.ListServiceCategories)
		api.Get("/category-groups", h.ListCategoryGroups)
		api.Get("/categories/{slug}/services", h.ListCategoryServices)

		optionalAuth := middleware.OptionalAuth(h.JWT, h.Users, h.Guides)
		api.With(optionalAuth).Get("/providers/{slug}", h.GetProviderPublic)
		api.Get("/jobs", h.ListJobs)
		api.Get("/jobs/{id}", h.GetJob)
		api.Get("/classifieds/categories", h.ListClassifiedCategories)
		api.With(optionalAuth).Get("/classifieds", h.ListClassifieds)
		api.With(optionalAuth).Get("/classifieds/{id}", h.GetClassified)
		api.Get("/looking-requests", h.ListLookingRequests)

		api.Get("/site", h.GetSite)
		api.Get("/home", h.GetHomePage)
		api.Get("/home/banners/{page:svit|servis}", h.GetBanner)
		api.Get("/home/feed", h.GetHomeFeed)
		api.Get("/seo/page-meta", h.GetSpaPageMetaJSON)
		api.Get("/seo/profile-alias", h.ProfileAliasLookup)
		api.With(middleware.AuthRateLimit(20, time.Minute, cfg.TrustProxy)).Post("/cookie-consent", h.AcceptCookieConsent)
		api.Post("/telegram/webhook", h.TelegramWebhook)

		api.With(optionalAuth).Post("/contacts/reveal", h.RevealContacts)

		api.Get("/guides/top", h.ListTopGuides)
		api.Get("/guides/{slug}/excursions", h.ListGuideExcursions)
		api.Get("/guides/{slug}/articles", h.ListGuideArticlesPublic)
		api.Get("/guides", h.ListGuides)
		api.Get("/guides/{slug}", h.GetGuide)

		api.Get("/transport/popular-routes", h.ListTransportPopularRoutes)
		api.Get("/transport/reviews", h.ListTransportReviews)
		api.Get("/services/reviews", h.ListServiceReviews)
		api.Get("/transport/search", h.SearchTransportSegments)
		api.With(optionalAuth).Get("/transport/rides", h.ListTransportRides)
		api.With(optionalAuth).Get("/transport/rides/{id}", h.GetTransportRide)
		api.Get("/transport/rides/{id}/companions", h.GetTransportRideCompanions)
		api.Get("/carriers", h.ListCarriers)
		api.With(optionalAuth).Get("/carriers/{slug}", h.GetCarrierPublic)
		api.Get("/excursions", h.ListExcursions)
		api.With(optionalAuth).Get("/excursions/{slug}/dates", h.ListExcursionDatesPublic)
		api.With(optionalAuth).Get("/excursions/{slug}", h.GetExcursion)
		api.With(optionalAuth, middleware.AuthRateLimit(60, time.Minute, cfg.TrustProxy)).Post("/guide-events", h.TrackGuideEvent)
		api.With(optionalAuth, middleware.AuthRateLimit(120, time.Minute, cfg.TrustProxy)).Post("/analytics/event", h.TrackCatalogEvent)

		// Тури (багатоденні збірні поїздки).
		api.Get("/tours", h.ListTours)
		api.With(optionalAuth).Get("/tours/{slug}", h.GetTourPublic)
		api.Get("/tour-countries", h.ListTourCountries)
		api.Get("/tour-categories", h.ListTourCategories)
		api.Get("/tour-categories/{slug}", h.GetTourCategory)
		api.With(optionalAuth, middleware.AuthRateLimit(60, time.Minute, cfg.TrustProxy)).Post("/tours/contact-events", h.TrackTourContact)

		api.Get("/articles", h.ListArticlesPublic)
		api.Get("/articles/{slug}", h.GetArticlePublic)
		api.Get("/articles/{slug}/cities", h.ListArticleCitiesPublic)
		api.Get("/cities/{slug}/articles", h.ListCityArticlesPublic)
		api.Get("/info", h.ListInfoArticlesPublic)
		api.Get("/info/{slug}", h.GetInfoArticlePublic)
		api.With(optionalAuth).Get("/forums", h.ListForums)
		api.Get("/forums/topics/recent", h.ListRecentForumTopics)
		api.With(optionalAuth).Get("/forums/topics/{id}/longpoll", h.ForumTopicLongpoll)
		api.With(optionalAuth).Get("/forums/topics/{id}", h.GetForumTopic)
		api.With(optionalAuth).Get("/forums/{slug}", h.GetForum)
		api.Get("/place-pages/{type}/{slug}", h.GetPlacePagePublic)

		api.Get("/reviews", h.ListReviewsPublic)
		api.Get("/reviews/photos", h.ListReviewPhotosPublic)

		api.Get("/media/public/{key}", h.ServePublicMedia)
		api.With(middleware.AuthRateLimit(30, time.Minute, cfg.TrustProxy)).Post("/favorites/resolve", h.ResolveFavorites)

		authMW := middleware.Auth(h.JWT, h.Users, h.Guides)
		rbacMW := middleware.RBAC(h.Enforcer)

		api.Group(func(pr chi.Router) {
			pr.Use(authMW)
			pr.Get("/account/me", h.Me)
			pr.Put("/account/profile", h.UpdateAccountProfile)
			pr.Put("/account/avatar", h.UpdateAccountAvatar)
			pr.Put("/account/password", h.ChangeAccountPassword)
			pr.Get("/account/identities", h.ListAccountIdentities)
			pr.Delete("/account/identities/{provider}", h.UnlinkAccountIdentity)
			pr.Get("/account/guide/profile", h.GetGuideProfile)
			pr.Put("/account/guide/profile", h.UpdateGuideProfile)
			// Фото профілю гіда до першого збереження: роль гіда ще не видана, тому /media (RBAC) недоступний.
			pr.With(middleware.UserRateLimit(20, time.Minute, cfg.TrustProxy)).Post("/account/guide/avatar", h.UploadMedia)
			pr.With(
				middleware.UserRateLimit(10, time.Minute, cfg.TrustProxy),
				middleware.UserRateLimit(60, time.Hour, cfg.TrustProxy),
			).Post("/account/guide/ai/improve-text", h.AIImproveText)
			pr.Get("/favorites", h.ListFavorites)
			pr.Post("/favorites", h.ToggleFavorite)
			pr.Post("/favorites/import", h.ImportFavorites)
			pr.Post("/reviews", h.CreateReview)
			pr.Post("/reviews/photos", h.UploadReviewPhoto)
			pr.Post("/reviews/{id}/comments", h.CreateReviewComment)
			pr.With(
				middleware.UserRateLimit(5, time.Minute, cfg.TrustProxy),
				middleware.UserRateLimit(20, 24*time.Hour, cfg.TrustProxy),
			).Post("/platform-reviews", h.CreatePlatformReview)
			pr.Get("/account/services/reviews", h.ListOwnServiceReviews)
			pr.Post("/looking-requests", h.CreateLookingRequest)
			pr.Get("/notifications", h.ListNotifications)
			pr.Get("/notifications/longpoll", h.Longpoll)
			pr.Patch("/notifications/read-all", h.MarkAllNotificationsRead)
			pr.Patch("/notifications/{id}/read", h.MarkNotificationRead)
			pr.Post("/inquiries", h.CreateInquiry)
			pr.Get("/inquiries", h.ListMyInquiries)
			pr.Get("/inquiries/{id}", h.GetInquiry)
			pr.Patch("/inquiries/{id}", h.PatchInquiry)
			pr.Get("/inquiries/{id}/messages", h.ListInquiryMessages)
			pr.Get("/inquiries/{id}/messages/longpoll", h.LongpollInquiryMessages)
			pr.Post("/inquiries/{id}/messages", h.PostInquiryMessage)
			pr.Post("/inquiries/{id}/help", h.RequestInquiryHelp)
			pr.Post("/inquiries/{id}/read", h.MarkInquiryRead)
			pr.Post("/inquiries/{id}/attachments", h.UploadInquiryAttachment)
			pr.Get("/inquiries/{id}/ws", h.InquiryWebSocket)
			// Кабінет організатора турів: доступний будь-якому акаунту (гід, компанія, приватна особа);
			// права перевіряються за профілем організатора в хендлерах.
			pr.Get("/account/organizer", h.GetOrganizerAccount)
			pr.Put("/account/organizer/profile", h.SaveOrganizerProfile)
			pr.With(middleware.UserRateLimit(30, time.Minute, cfg.TrustProxy)).Post("/account/organizer/media", h.UploadOrganizerMedia)
			pr.Get("/account/organizer/tours", h.ListOrganizerTours)
			pr.Post("/account/organizer/tours", h.CreateOrganizerTour)
			pr.Get("/account/organizer/tours/{id}", h.GetOrganizerTour)
			pr.Put("/account/organizer/tours/{id}", h.UpdateOrganizerTour)
			pr.Delete("/account/organizer/tours/{id}", h.DeleteOrganizerTour)
			pr.Post("/account/organizer/tours/{id}/submit", h.SubmitOrganizerTour)
			pr.Post("/account/organizer/tours/{id}/withdraw", h.WithdrawOrganizerTour)
			pr.Post("/account/organizer/tours/{id}/discard-changes", h.DiscardOrganizerTourChanges)
			pr.Post("/account/organizer/tours/{id}/unpublish", h.UnpublishOrganizerTour)
			pr.Post("/account/organizer/tours/{id}/departures", h.CreateOrganizerDepartures)
			pr.Put("/account/organizer/tours/{id}/departures/{depId}", h.UpdateOrganizerDeparture)
			pr.Delete("/account/organizer/tours/{id}/departures/{depId}", h.DeleteOrganizerDeparture)
			pr.Post("/account/organizer/tours/{id}/departures/{depId}/seats", h.AdjustOrganizerSeats)
			pr.Get("/account/organizer/tours/{id}/departures/{depId}/seat-log", h.OrganizerSeatLog)
			pr.Get("/account/organizer/inquiries", h.ListOrganizerInquiries)
			pr.Get("/tours/{id}/my-chat", h.GetMyTourChat)
			pr.With(middleware.UserRateLimit(10, time.Minute, cfg.TrustProxy)).Post("/tour-inquiries", h.CreateTourInquiry)
			pr.Get("/tour-inquiries", h.ListMyTourInquiries)
			pr.Get("/tour-inquiries/{id}", h.GetTourInquiry)
			pr.Patch("/tour-inquiries/{id}", h.PatchTourInquiry)
			pr.Get("/tour-inquiries/{id}/messages", h.ListTourInquiryMessages)
			pr.With(middleware.UserRateLimit(60, time.Minute, cfg.TrustProxy)).Post("/tour-inquiries/{id}/messages", h.PostTourInquiryMessage)
			pr.Post("/tour-inquiries/{id}/read", h.MarkTourInquiryRead)
			pr.Post("/forums/{slug}/topics", h.CreateForumTopic)
			pr.Post("/forums/topics/{id}/posts", h.CreateForumPost)
			pr.Post("/forums/topics/{id}/read", h.MarkForumTopicRead)
			pr.Post("/forums/topics/{id}/unread", h.MarkForumTopicUnread)
			pr.Post("/forums/mark-all-read", h.MarkForumsAllRead)
			pr.Get("/forums/unread-summary", h.ForumUnreadSummary)
		})

		api.Group(func(gr chi.Router) {
			gr.Use(authMW, rbacMW)
			gr.Get("/account/guide/dashboard", h.GuideDashboard)
			gr.Post("/account/guide/documents", h.UploadDocument)
			gr.With(middleware.AuthRateLimit(60, time.Minute, cfg.TrustProxy)).Post("/account/guide/wizard-events", h.TrackWizardEvents)
			gr.Post("/account/guide/video", h.UploadGuideVideo)
			gr.Get("/account/guide/documents", h.ListDocuments)
			gr.Post("/account/guide/cities", h.AddGuideCity)
			gr.Put("/account/guide/cities", h.SetGuideCities)
			gr.Delete("/account/guide/cities/{cityId}", h.RemoveGuideCity)
			gr.Put("/account/guide/countries", h.SetGuideCountries)
			gr.Post("/account/guide/geo/cities", h.CreateGuideGeoCity)
			gr.Post("/account/geo/cities", h.CreateGuideGeoCity)
			gr.Get("/account/guide/billing/plans", h.ListPlans)
			gr.Get("/account/guide/billing/status", h.GetBillingStatus)
			gr.Post("/account/guide/billing/checkout", h.Checkout)
			gr.Post("/account/guide/billing/confirm/{id}", h.GuideConfirmPayment)
			gr.Get("/account/guide/subscription", h.GetSubscription)
			gr.Get("/account/guide/excursions", h.ListMyExcursions)
			gr.Get("/account/guide/excursions/{id}", h.GetMyExcursion)
			gr.Post("/account/guide/excursions", h.CreateExcursion)
			gr.Put("/account/guide/excursions/{id}", h.UpdateExcursion)
			gr.Delete("/account/guide/excursions/{id}", h.DeleteExcursion)
			gr.Post("/account/guide/excursions/{id}/submit", h.SubmitExcursion)
			gr.Post("/account/guide/excursions/{id}/draft", h.DraftExcursion)
			gr.Get("/account/guide/inquiries", h.ListGuideInquiries)
			gr.Get("/account/guide/clients", h.ListGuideClients)
			gr.Get("/account/guide/agenda", h.GuideAgenda)
			gr.Get("/account/guide/stats", h.GuideInquiryStats)
			gr.Get("/account/guide/calendar", h.ListSlots)
			gr.Post("/account/guide/calendar", h.CreateSlot)
			gr.Post("/account/guide/calendar/by-date", h.CreateSlotByDate)
			gr.Put("/account/guide/calendar/days", h.SetCalendarDays)
			gr.Delete("/account/guide/calendar/{id}", h.DeleteSlot)
			gr.Get("/account/guide/excursions/{id}/dates", h.ListMyExcursionDates)
			gr.Post("/account/guide/excursions/{id}/dates", h.CreateExcursionDate)
			gr.Put("/account/guide/excursions/{id}/dates/days", h.SetCalendarDays)
			gr.Delete("/account/guide/excursions/{id}/dates/{dateId}", h.DeleteExcursionDate)
			gr.Post("/reviews/{id}/dispute", h.DisputeReview)
			gr.Post("/media", h.UploadMedia)
			h.RegisterGuideArticleRoutes(gr)
		})

		api.Group(func(pr chi.Router) {
			pr.Use(authMW)
			pr.Post("/account/provider/register", h.RegisterProvider)
			pr.Get("/account/provider", h.GetProviderAccount)
			pr.Put("/account/provider/profile", h.UpdateProviderAccount)
			pr.With(
				middleware.UserRateLimit(5, time.Minute, cfg.TrustProxy),
				middleware.UserRateLimit(30, time.Hour, cfg.TrustProxy),
			).Post("/account/provider/submit", h.SubmitProviderBusiness)
			// Фото бізнесу до першої відправки: роль автора ще не видана, тому /media (RBAC) недоступний.
			pr.With(middleware.UserRateLimit(30, time.Minute, cfg.TrustProxy)).Post("/account/provider/media", h.UploadProviderMedia)
			pr.Post("/account/provider/offerings", h.UpsertProviderOffering)
			pr.Post("/account/provider/points", h.UpsertProviderPoint)
			pr.Post("/account/provider/offering-points", h.LinkOfferingPoint)
			pr.Post("/account/provider/zones", h.UpsertProviderZone)
			pr.Post("/account/provider/service-suggestions", h.CreateServiceSuggestion)
			pr.Get("/account/provider/jobs", h.ListProviderJobs)
			pr.With(
				middleware.UserRateLimit(10, time.Minute, cfg.TrustProxy),
				middleware.UserRateLimit(30, time.Hour, cfg.TrustProxy),
			).Post("/account/provider/jobs", h.CreateProviderJob)
			pr.Get("/account/provider/jobs/{id}", h.GetProviderJob)
			pr.Put("/account/provider/jobs/{id}", h.UpdateProviderJob)
			pr.Delete("/account/provider/jobs/{id}", h.DeleteProviderJob)
			pr.Post("/account/provider/jobs/{id}/close", h.CloseProviderJob)
			pr.Post("/account/provider/jobs/{id}/extend", h.ExtendProviderJob)
			// Форум /servis/forum: писати може будь-який акаунт, бізнес не потрібен.
			pr.Get("/account/classifieds", h.ListMyClassifieds)
			pr.With(
				middleware.UserRateLimit(5, time.Minute, cfg.TrustProxy),
				middleware.UserRateLimit(30, time.Hour, cfg.TrustProxy),
			).Post("/account/classifieds", h.CreateClassified)
			pr.With(middleware.UserRateLimit(30, time.Minute, cfg.TrustProxy)).Post("/account/classifieds/media", h.UploadClassifiedMedia)
			classifiedWrites := pr.With(middleware.UserRateLimit(30, time.Minute, cfg.TrustProxy))
			pr.Get("/account/classifieds/{id}", h.GetMyClassified)
			classifiedWrites.Put("/account/classifieds/{id}", h.UpdateClassified)
			classifiedWrites.Delete("/account/classifieds/{id}", h.DeleteClassified)
			classifiedWrites.Post("/account/classifieds/{id}/withdraw", h.WithdrawClassified)
			classifiedWrites.Post("/account/classifieds/{id}/extend", h.ExtendClassified)
			classifiedWrites.Put("/classifieds/{id}/recommendation", h.RecommendClassified)
			classifiedWrites.Delete("/classifieds/{id}/recommendation", h.UnrecommendClassified)
			pr.With(
				middleware.UserRateLimit(5, time.Minute, cfg.TrustProxy),
				middleware.UserRateLimit(20, 24*time.Hour, cfg.TrustProxy),
			).Post("/complaints", h.CreateComplaint)
			pr.Get("/account/transport/rides", h.ListMyTransportRides)
			pr.Post("/account/transport/rides", h.CreateTransportRide)
			pr.Put("/account/transport/rides/{id}", h.UpdateTransportRide)
			pr.Delete("/account/transport/rides/{id}", h.DeleteTransportRide)
			pr.Post("/account/transport/rides/{id}/unpublish", h.UnpublishTransportRide)
			pr.Post("/account/transport/rides/{id}/cancel", h.CancelTransportRide)
			pr.Get("/account/transport/rides/{id}/departures", h.ListTransportDepartures)
			pr.Post("/account/transport/rides/{id}/departures", h.AddTransportDepartures)
			pr.Put("/account/transport/rides/{id}/departures/{departureID}", h.UpdateTransportDeparture)
			pr.Post("/account/transport/rides/{id}/departures/{departureID}/cancel", h.CancelTransportDeparture)
			pr.Get("/account/transport/notification-settings", h.GetTransportNoticeSettings)
			pr.Put("/account/transport/notification-settings", h.SaveTransportNoticeSettings)
			pr.Post("/account/transport/bookings", h.CreateTransportBooking)
			pr.Get("/account/transport/bookings", h.ListMyTransportBookings)
			pr.Get("/account/transport/bookings/incoming", h.ListIncomingTransportBookings)
			pr.Get("/account/transport/bookings/{id}", h.GetTransportBooking)
			pr.Patch("/account/transport/bookings/{id}/status", h.UpdateTransportBookingStatus)
			pr.With(middleware.UserRateLimit(10, time.Minute, cfg.TrustProxy)).
				Put("/account/transport/bookings/{id}/review", h.SaveTransportBookingReview)
			pr.Get("/account/carrier/billing/plans", h.ListCarrierBillingPlans)
			pr.Get("/account/carrier/billing/status", h.GetCarrierBillingStatus)
			pr.Post("/account/carrier/billing/checkout", h.CarrierBillingCheckout)
			pr.Post("/account/carrier/billing/confirm/{id}", h.CarrierBillingConfirm)
			pr.Get("/account/carrier", h.GetCarrierAccount)
			pr.Put("/account/carrier/profile", h.UpsertCarrierAccount)
			pr.Post("/account/carrier/vehicles", h.CreateCarrierVehicle)
			pr.Put("/account/carrier/vehicles/{id}", h.UpdateCarrierVehicle)
			pr.Delete("/account/carrier/vehicles/{id}", h.DeleteCarrierVehicle)
			pr.Post("/account/carrier/vehicles/{id}/archive", h.ArchiveCarrierVehicle)
			pr.Get("/account/carrier/documents", h.ListCarrierDocuments)
			pr.With(middleware.UserRateLimit(20, time.Minute, cfg.TrustProxy)).Put("/account/carrier/documents/{type}", h.PutCarrierDocument)
			pr.Delete("/account/carrier/documents/{type}", h.DeleteCarrierDocument)
		})

		api.Group(func(pr chi.Router) {
			pr.Use(authMW, rbacMW)
			pr.Post("/looking-requests/{id}/respond", h.RespondLookingRequest)
		})

		api.Group(func(mr chi.Router) {
			mr.Use(authMW, rbacMW)
			mr.Get("/moderator/excursions", h.ModListExcursions)
			mr.Post("/moderator/excursions/{id}/approve", h.ApproveExcursion)
			mr.Post("/moderator/excursions/{id}/reject", h.RejectExcursion)
			mr.Get("/moderator/reviews", h.ModListReviews)
			mr.Post("/moderator/reviews/{id}/approve", h.ApproveReview)
			mr.Get("/moderator/documents", h.ModListDocuments)
			mr.Get("/moderator/geo/countries", h.ListCountriesAdmin)
			mr.Post("/moderator/geo/countries", h.CreateCountry)
			mr.Patch("/moderator/geo/countries/{id}", h.UpdateCountryCover)
			mr.Post("/moderator/geo/regions", h.CreateRegion)
			mr.Post("/moderator/geo/cities", h.CreateCity)
			mr.Get("/moderator/transport/rides", h.ModListTransportRides)
			mr.Post("/moderator/transport/rides/{id}/approve", h.ModApproveTransportRide)
			mr.Post("/moderator/transport/rides/{id}/reject", h.ModRejectTransportRide)
			mr.Get("/moderator/transport/reviews", h.ModListTransportReviews)
			mr.Post("/moderator/transport/reviews/{id}/publish", h.ModPublishTransportReview)
			mr.Post("/moderator/transport/reviews/{id}/reject", h.ModRejectTransportReview)
			mr.Get("/moderator/services/reviews", h.ModListServiceReviews)
			mr.Post("/moderator/services/reviews/{id}/publish", h.ModPublishServiceReview)
			mr.Post("/moderator/services/reviews/{id}/reject", h.ModRejectServiceReview)
			mr.Get("/moderator/carriers", h.ModListCarriers)
			mr.Post("/moderator/carriers/{id}/approve", h.ModApproveCarrier)
			mr.Post("/moderator/carriers/{id}/reject", h.ModRejectCarrier)
			mr.Post("/moderator/carriers/{id}/verify/{field}", h.ModVerifyCarrier)
			h.RegisterModeratorArticleRoutes(mr)

			// Marketplace (servis) admin/moderator routes
			mr.Get("/moderator/providers", h.ModListProviders)
			mr.Post("/moderator/providers/{id}", h.ModUpdateProvider)
			mr.Get("/moderator/offerings", h.ModListOfferings)
			mr.Post("/moderator/offerings/{id}", h.ModUpdateOffering)
			mr.Get("/moderator/classifieds", h.ModListClassifieds)
			mr.Get("/moderator/classifieds/{id}", h.ModGetClassified)
			mr.Post("/moderator/classifieds/{id}/publish", h.ModPublishClassified)
			mr.Post("/moderator/classifieds/{id}/reject", h.ModRejectClassified)
			mr.Post("/moderator/classifieds/{id}/unpublish", h.ModUnpublishClassified)
			mr.Get("/moderator/complaints", h.ModListComplaints)
			mr.Post("/moderator/complaints/{id}", h.ModUpdateComplaint)
		})

		api.Group(func(ar chi.Router) {
			ar.Use(authMW, rbacMW)
			ar.Get("/admin/users", h.AdminUsers)
			ar.Delete("/admin/users/{id}", h.AdminDeleteUser)
			ar.Patch("/admin/users/{id}/login", h.AdminUpdateUserLogin)
			ar.Put("/admin/users/{id}/roles", h.AdminSetUserRole)
			ar.Patch("/admin/guides/{id}/slug", h.AdminUpdateGuideSlug)
			ar.Patch("/admin/providers/{id}/slug", h.AdminUpdateProviderSlug)
			ar.Patch("/admin/carriers/{id}/slug", h.AdminUpdateCarrierSlug)
			ar.Get("/admin/analytics", h.AdminAnalytics)
			ar.Get("/admin/analytics/rankings", h.AdminAnalyticsRankings)
			ar.Get("/admin/analytics/events", h.AdminAnalyticsEvents)
			ar.Get("/admin/inquiries", h.AdminListInquiries)
			ar.Get("/admin/plans", h.ListPlans)
			ar.Get("/admin/settings", h.AdminGetSettings)
			ar.Put("/admin/settings", h.AdminSetSettings)
			ar.Post("/admin/settings/test-mail", h.AdminTestMail)
			ar.Post("/admin/auth/clear-rate-limit", h.AdminClearLoginRateLimit)
			ar.Get("/admin/site-content", h.AdminGetSiteContent)
			ar.Put("/admin/site-content", h.AdminSetSiteContent)
			ar.Route("/admin/home/banners/{page:svit|servis}", func(b chi.Router) {
				b.Get("/draft", h.AdminGetHomeDraft)
				b.Put("/draft", h.AdminSaveHomeDraft)
				b.Post("/publish", h.AdminPublishHome)
				b.Get("/versions", h.AdminListHomeVersions)
				b.Post("/versions/{id}/restore", h.AdminRestoreHomeVersion)
			})
			ar.Get("/admin/home/draft", h.AdminGetHomeDraft)
			ar.Put("/admin/home/draft", h.AdminSaveHomeDraft)
			ar.Post("/admin/home/publish", h.AdminPublishHome)
			ar.Get("/admin/home/feed", h.AdminGetHomeFeed)
			ar.Post("/admin/home/media", h.AdminUploadHomePhoto)
			ar.Get("/admin/home/versions", h.AdminListHomeVersions)
			ar.Post("/admin/home/versions/{id}/restore", h.AdminRestoreHomeVersion)
			ar.Get("/admin/home/settings", h.AdminGetHomeSettings)
			ar.Put("/admin/home/settings", h.AdminSetHomeSettings)
			ar.Get("/admin/audit", h.AdminAudit)
			ar.Get("/admin/cookie-consents", h.AdminCookieConsents)
			ar.Get("/admin/guides", h.AdminListGuides)
			ar.Get("/admin/guides/documents/{id}", h.AdminServeGuideDocument)
			ar.Put("/admin/guides/{id}", h.AdminUpdateGuide)
			ar.Delete("/admin/guides/{id}", h.AdminDeleteGuide)
			ar.Post("/admin/guides/{id}/bypass", h.AdminBypass)
			ar.Post("/admin/guides/{id}/approve", h.AdminApproveGuide)
			ar.Post("/admin/guides/{id}/impersonate", h.AdminImpersonateGuide)
			ar.Get("/admin/excursions", h.AdminListExcursions)
			ar.Delete("/admin/excursions/{id}", h.AdminDeleteExcursion)
			ar.Get("/admin/reviews", h.AdminListReviews)
			ar.Delete("/admin/reviews/{id}", h.AdminDeleteReview)
			ar.Get("/admin/carriers", h.AdminListCarriers)
			ar.Put("/admin/carriers/{id}", h.AdminUpdateCarrier)
			ar.Get("/admin/carriers/{id}/documents", h.AdminListCarrierDocuments)
			ar.Get("/admin/carriers/documents/{id}/file", h.AdminServeCarrierDocument)
			ar.Post("/admin/carriers/{id}/bypass", h.AdminBypassCarrier)
			ar.Get("/admin/transport/rides", h.AdminListTransportRides)
			ar.Put("/admin/transport/rides/{id}", h.AdminUpdateTransportRide)

			// Marketplace (servis) admin routes
			ar.Get("/admin/providers", h.AdminListProviders)
			ar.Put("/admin/providers/{id}", h.AdminUpdateProvider)
			ar.Get("/admin/offerings", h.AdminListOfferings)
			ar.Put("/admin/offerings/{id}", h.AdminUpdateOffering)
			ar.Get("/admin/complaints", h.AdminListComplaints)
			ar.Put("/admin/complaints/{id}", h.AdminUpdateComplaint)

			ar.Get("/admin/tours", h.AdminListTours)
			ar.Put("/admin/articles/{id}/cities", h.SetArticleCitiesCMS)
			ar.Put("/admin/articles/{id}/info-meta", h.SaveArticleInfoMetaCMS)
			ar.Get("/admin/tours/{id}", h.AdminGetTour)
			ar.Post("/admin/tours/{id}/approve", h.AdminApproveTour)
			ar.Post("/admin/tours/{id}/reject", h.AdminRejectTour)
			ar.Post("/admin/tours/{id}/unpublish", h.AdminUnpublishTour)
			ar.Get("/admin/excursions/long/dry-run", h.AdminLongExcursionsDryRun)
			ar.Post("/admin/excursions/long/migrate", h.AdminMigrateLongExcursions)
			ar.Post("/admin/excursions/long/rollback", h.AdminRollbackLongExcursion)
			ar.Get("/admin/excursions/long/history", h.AdminLongExcursionsHistory)
			ar.Get("/admin/tour-categories", h.AdminListTourCategories)
			ar.Post("/admin/tour-categories", h.AdminSaveTourCategory)
			ar.Put("/admin/tour-categories/{id}", h.AdminSaveTourCategory)
			ar.Delete("/admin/tour-categories/{id}", h.AdminDeleteTourCategory)
			ar.Get("/admin/tour-organizers", h.AdminListTourOrganizers)
			ar.Post("/admin/tour-organizers/{id}/status", h.AdminSetTourOrganizerStatus)
			ar.Get("/admin/tour-inquiries", h.AdminListTourInquiries)

			h.RegisterAdminArticleRoutes(ar)
			ar.Get("/admin/place-pages", h.AdminListPlacePages)
			ar.Get("/admin/place-pages/{type}/{id}", h.AdminGetPlacePage)
			ar.Put("/admin/place-pages/{type}/{id}", h.AdminSavePlacePage)
			ar.Delete("/admin/place-pages/{type}/{id}", h.AdminDeletePlacePage)
			ar.Post("/payments/{id}/confirm", h.ConfirmPayment)
			ar.Get("/admin/deploy/info", h.AdminDeployInfo)
			ar.Get("/admin/deploy/status", h.AdminDeployStatus)
			ar.Get("/admin/deploy/logs", h.AdminDeployLogs)
			ar.Delete("/admin/deploy/logs", h.AdminClearDeployLogs)
			ar.Post("/admin/deploy", h.AdminStartDeploy)
		})
	})

	// HTML is served by Next.js. Go only keeps API, robots, sitemap, and legacy redirects.
	r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
		http.NotFound(w, req)
	})
	return r
}

const apexOrigin = "https://gaido-ua.com"

func sectionTrailingSlashRedirectMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if sectionTrailingSlashRedirect(w, r) {
			return
		}
		next.ServeHTTP(w, r)
	})
}

func legacySectionRedirectMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if collapsedSectionRedirect(w, r) {
			return
		}
		if legacySectionRedirect(w, r) {
			return
		}
		next.ServeHTTP(w, r)
	})
}

func sectionTrailingSlashRedirect(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		return false
	}
	for _, prefix := range sectionPrefixes {
		if r.URL.Path != prefix {
			continue
		}
		target := apexOrigin + prefix + "/"
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently)
		return true
	}
	return false
}

var sectionPrefixes = []string{"/svit", "/servis", "/vezu"}

func collapseDoubledPrefix(path string) (string, bool) {
	for _, prefix := range sectionPrefixes {
		doubled := prefix + prefix
		if path == doubled || strings.HasPrefix(path, doubled+"/") {
			return prefix + strings.TrimPrefix(path, doubled), true
		}
	}
	return path, false
}

func collapsedSectionRedirect(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		return false
	}
	path, ok := collapseDoubledPrefix(r.URL.Path)
	if !ok {
		return false
	}
	for {
		next, again := collapseDoubledPrefix(path)
		if !again {
			break
		}
		path = next
	}
	target := apexOrigin + path
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusMovedPermanently)
	return true
}

func legacyHostPrefix(host string) (string, bool) {
	switch normalizeHost(host) {
	case "svit.gaido-ua.com":
		return "/svit", true
	case "servis.gaido-ua.com":
		return "/servis", true
	case "vezu.gaido-ua.com":
		return "/vezu", true
	default:
		return "", false
	}
}

func legacySectionRedirect(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		return false
	}
	prefix, ok := legacyHostPrefix(r.Host)
	if !ok {
		return false
	}
	targetPath := r.URL.Path
	if targetPath != "/robots.txt" && targetPath != "/sitemap.xml" {
		if targetPath != prefix && !strings.HasPrefix(targetPath, prefix+"/") {
			targetPath = prefix + targetPath
		}
	}
	target := apexOrigin + targetPath
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusMovedPermanently)
	return true
}

func getHead(r chi.Router, pattern string, fn http.HandlerFunc) {
	r.Method(http.MethodGet, pattern, fn)
	r.Method(http.MethodHead, pattern, fn)
}

func normalizeHost(host string) string {
	h := host
	if i := strings.LastIndex(host, ":"); i != -1 {
		if strings.Count(host, ":") == 1 || strings.HasPrefix(host, "[") {
			h = host[:i]
		}
	}
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(h), "."))
}
