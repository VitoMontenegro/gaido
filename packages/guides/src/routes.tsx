import { Suspense, type ReactNode } from 'react'
import { Navigate, Route, useParams } from 'react-router-dom'
import { GuideGate } from '@gaido/ui-primitives/GuideGate'
import { RoleGate } from '@gaido/ui-primitives/RoleGate'
import GuideLayout from './components/crm/GuideLayout'
import ExternalRedirect from '@gaido/ui-primitives/ExternalRedirect'
import { lazyImport } from '@gaido/ui-primitives/lazyImport'
import { servicesUrl } from '@gaido/site-urls/site'

export function PageFallback() {
  return (
    <>
      <div className="border-b border-divider">
        <div className="container-site py-4">
          <div className="h-5 w-40 animate-pulse rounded bg-sand-100" aria-hidden />
        </div>
      </div>
      <div className="container-site py-8">
        <div className="h-9 w-64 max-w-full animate-pulse rounded bg-sand-100" aria-label="Завантаження" />
      </div>
    </>
  )
}

export function Lazy({ children }: { children: ReactNode }) {
  return <Suspense fallback={<PageFallback />}>{children}</Suspense>
}

function GuideCountryLegacyRedirect() {
  const { countrySlug = '' } = useParams()
  return <Navigate to={`/countries/${countrySlug}`} replace />
}

function PortalHomeRedirect() {
  return <Navigate to="/" replace />
}

const AllReviewsPage = lazyImport(() => import('@gaido/guides/pages/AllReviewsPage'))
const GuidesHomePage = lazyImport(() => import('@gaido/guides/pages/GuidesHomePage'))
const SearchPage = lazyImport(() => import('@gaido/guides/pages/SearchPage'))
const GuidePage = lazyImport(() => import('@gaido/guides/pages/GuidePage'))
const ExcursionPage = lazyImport(() => import('@gaido/guides/pages/ExcursionPage'))
const GuidesListPage = lazyImport(() => import('@gaido/guides/pages/CatalogPages').then((m) => ({ default: m.default })))
const LoginPage = lazyImport(() => import('@gaido/guides/pages/AuthPages').then((m) => ({ default: m.default })))
const RegisterChoicePage = lazyImport(() => import('@gaido/guides/pages/AuthPages').then((m) => ({ default: m.RegisterChoicePage })))
const RegisterTouristPage = lazyImport(() => import('@gaido/guides/pages/AuthPages').then((m) => ({ default: m.RegisterTouristPage })))
const RegisterGuidePage = lazyImport(() => import('@gaido/guides/pages/AuthPages').then((m) => ({ default: m.RegisterGuidePage })))
const ForgotPasswordPage = lazyImport(() => import('@gaido/guides/pages/AuthPages').then((m) => ({ default: m.ForgotPasswordPage })))
const ResetPasswordPage = lazyImport(() => import('@gaido/guides/pages/AuthPages').then((m) => ({ default: m.ResetPasswordPage })))
const LegalDocumentPage = lazyImport(() => import('@gaido/guides/components/LegalDocumentPage'))
const AccountPage = lazyImport(() => import('@gaido/guides/pages/AccountPages').then((m) => ({ default: m.default })))
const TouristInquiriesPage = lazyImport(() => import('@gaido/guides/pages/TouristInquiriesPage'))
const TouristInquiryThreadPage = lazyImport(() => import('@gaido/guides/pages/TouristInquiriesPage').then((m) => ({ default: m.TouristInquiryThreadPage })))
const GuideInquiriesPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideInquiriesPage').then((m) => ({ default: m.GuideInquiriesPage })),
)
const GuideInquiryThreadPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideInquiryThreadPage').then((m) => ({ default: m.GuideInquiryThreadPage })),
)
const GuideClientsPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideClientsPage').then((m) => ({ default: m.GuideClientsPage })),
)
const GuideStatsPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideStatsPage').then((m) => ({ default: m.GuideStatsPage })),
)
const GuideMorePage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideMorePage').then((m) => ({ default: m.GuideMorePage })),
)
const FavoritesPage = lazyImport(() => import('@gaido/guides/pages/FavoritesPage'))
const SettingsPage = lazyImport(() => import('@gaido/guides/pages/AccountPages').then((m) => ({ default: m.SettingsPage })))
const GuideOverviewPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideOverviewPage').then((m) => ({ default: m.GuideOverviewPage })),
)
const GuideProfilePage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideProfilePage').then((m) => ({ default: m.GuideProfilePage })),
)
const GuideBillingPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideBillingPage').then((m) => ({ default: m.GuideBillingPage })),
)
const GuideDocumentsPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideDocumentsPage').then((m) => ({ default: m.GuideDocumentsPage })),
)
const GuideExcursionsPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideExcursionsPage').then((m) => ({ default: m.GuideExcursionsPage })),
)
const GuideCalendarPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideCalendarPage').then((m) => ({ default: m.GuideCalendarPage })),
)
const GuideArticlesPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideArticlesPage').then((m) => ({ default: m.GuideArticlesPage })),
)
const GuideReviewsPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideReviewsPage').then((m) => ({ default: m.GuideReviewsPage })),
)
const GuideInstructionsPage = lazyImport(() =>
  import('@gaido/guides/pages/guide/GuideInstructionsPage').then((m) => ({ default: m.GuideInstructionsPage })),
)
const CityPage = lazyImport(() => import('@gaido/guides/pages/CityMapPages'))
const CountriesPage = lazyImport(() =>
  import('@gaido/guides/pages/CityMapPages').then((m) => ({ default: m.CountriesPage })),
)
const CreateExcursionPage = lazyImport(() => import('@gaido/guides/pages/CreateExcursionPage'))
const EditExcursionPage = lazyImport(() => import('@gaido/guides/pages/EditExcursionPage'))
const JournalListPage = lazyImport(() => import('@gaido/guides/pages/JournalPages').then((m) => ({ default: m.JournalListPage })))
const JournalArticlePage = lazyImport(() => import('@gaido/guides/pages/JournalPages').then((m) => ({ default: m.JournalArticlePage })))
const InfoHubPage = lazyImport(() => import('@gaido/guides/pages/InfoPages').then((m) => ({ default: m.InfoHubPage })))
const InfoArticlePage = lazyImport(() => import('@gaido/guides/pages/InfoPages').then((m) => ({ default: m.InfoArticlePage })))
const AboutPage = lazyImport(() => import('@gaido/guides/pages/AboutPage'))
const ForumIndexPage = lazyImport(() => import('@gaido/guides/pages/ForumPages'))
const ForumBoardPage = lazyImport(() => import('@gaido/guides/pages/ForumPages').then((m) => ({ default: m.ForumBoardPage })))
const ForumTopicPage = lazyImport(() => import('@gaido/guides/pages/ForumPages').then((m) => ({ default: m.ForumTopicPage })))
const SeoCityPage = lazyImport(() => import('@gaido/guides/pages/SeoCityPage'))
const CountryExcursionsPage = lazyImport(() => import('@gaido/guides/pages/CountryExcursionsPage'))
const ToursCatalogPage = lazyImport(() => import('@gaido/guides/pages/tours/ToursCatalogPage'))
const TourPage = lazyImport(() => import('@gaido/guides/pages/tours/TourPage'))
const RegisterOrganizerPage = lazyImport(() => import('@gaido/guides/pages/tours/TourAccountPages').then((m) => ({ default: m.RegisterOrganizerPage })))
const TouristTourInquiriesPage = lazyImport(() => import('@gaido/guides/pages/tours/TourAccountPages').then((m) => ({ default: m.TouristTourInquiriesPage })))
const TouristTourInquiryThreadPage = lazyImport(() => import('@gaido/guides/pages/tours/TourAccountPages').then((m) => ({ default: m.TouristTourInquiryThreadPage })))
const OrganizerLayout = lazyImport(() => import('@gaido/guides/pages/organizer/OrganizerLayout'))
const OrganizerOverviewPage = lazyImport(() => import('@gaido/guides/pages/organizer/OrganizerPages').then((m) => ({ default: m.OrganizerOverviewPage })))
const OrganizerProfilePage = lazyImport(() => import('@gaido/guides/pages/organizer/OrganizerPages').then((m) => ({ default: m.OrganizerProfilePage })))
const OrganizerToursPage = lazyImport(() => import('@gaido/guides/pages/organizer/OrganizerPages').then((m) => ({ default: m.OrganizerToursPage })))
const OrganizerTariffsPage = lazyImport(() => import('@gaido/guides/pages/organizer/OrganizerPages').then((m) => ({ default: m.OrganizerTariffsPage })))
const OrganizerInquiriesPage = lazyImport(() => import('@gaido/guides/pages/organizer/OrganizerPages').then((m) => ({ default: m.OrganizerInquiriesPage })))
const OrganizerInquiryThreadPage = lazyImport(() => import('@gaido/guides/pages/organizer/OrganizerPages').then((m) => ({ default: m.OrganizerInquiryThreadPage })))
const OrganizerTourEditPage = lazyImport(() => import('@gaido/guides/pages/organizer/OrganizerTourEditPage'))
const AdminPage = lazyImport(() => import('@gaido/portal-shell/pages/AdminPages').then((m) => ({ default: m.default })))
const ModeratorPage = lazyImport(() => import('@gaido/portal-shell/pages/AdminPages').then((m) => ({ default: m.ModeratorPage })))
const DeployPage = lazyImport(() => import('@gaido/portal-shell/pages/DeployPage'))

export function guideAccountRoutes() {
  return (
    <>
      <Route path="/account" element={<Lazy><AccountPage /></Lazy>} />
      <Route path="/account/inquiries/:id" element={<Lazy><TouristInquiryThreadPage /></Lazy>} />
      <Route path="/account/inquiries" element={<Lazy><TouristInquiriesPage /></Lazy>} />
      <Route path="/account/favorites" element={<Navigate to="/favorites" replace />} />
      <Route path="/account/settings" element={<Lazy><SettingsPage /></Lazy>} />
      <Route path="/account/guide/billing" element={<GuideGate><Lazy><GuideBillingPage /></Lazy></GuideGate>} />
      <Route path="/account/guide/instructions" element={<GuideGate><Lazy><GuideInstructionsPage /></Lazy></GuideGate>} />
      <Route path="/account/guide/profile" element={<Lazy><GuideProfilePage /></Lazy>} />
      <Route path="/account/guide/documents" element={<GuideGate><Lazy><GuideDocumentsPage /></Lazy></GuideGate>} />
      <Route path="/account/guide/excursions/new" element={<GuideGate><Lazy><CreateExcursionPage /></Lazy></GuideGate>} />
      <Route path="/account/guide/excursions/:id/edit" element={<GuideGate><Lazy><EditExcursionPage /></Lazy></GuideGate>} />
      <Route path="/account/guide/excursions" element={<GuideGate><Lazy><GuideExcursionsPage /></Lazy></GuideGate>} />
      <Route path="/account/guide/reviews" element={<GuideGate><Lazy><GuideReviewsPage /></Lazy></GuideGate>} />
      <Route path="/account/guide/articles" element={<GuideGate><Lazy><GuideArticlesPage /></Lazy></GuideGate>} />
      <Route path="/account/tour-inquiries/:id" element={<Lazy><TouristTourInquiryThreadPage /></Lazy>} />
      <Route path="/account/tour-inquiries" element={<Lazy><TouristTourInquiriesPage /></Lazy>} />
      {/* Кабінет організатора турів: гіди та інші організатори (компанії, приватні особи). */}
      <Route path="/account/tours" element={<Lazy><OrganizerLayout /></Lazy>}>
        <Route index element={<Lazy><OrganizerOverviewPage /></Lazy>} />
        <Route path="profile" element={<Lazy><OrganizerProfilePage /></Lazy>} />
        <Route path="tariffs" element={<Lazy><OrganizerTariffsPage /></Lazy>} />
        <Route path="list" element={<Lazy><OrganizerToursPage /></Lazy>} />
        <Route path="new" element={<Lazy><OrganizerTourEditPage /></Lazy>} />
        <Route path=":id/edit" element={<Lazy><OrganizerTourEditPage /></Lazy>} />
        <Route path="inquiries/:id" element={<Lazy><OrganizerInquiryThreadPage /></Lazy>} />
        <Route path="inquiries" element={<Lazy><OrganizerInquiriesPage /></Lazy>} />
      </Route>
      <Route path="/account/guide" element={<GuideLayout />}>
        <Route index element={<GuideGate><Lazy><GuideOverviewPage /></Lazy></GuideGate>} />
        <Route path="calendar" element={<GuideGate><Lazy><GuideCalendarPage /></Lazy></GuideGate>} />
        <Route path="inquiries/:id" element={<GuideGate><Lazy><GuideInquiryThreadPage /></Lazy></GuideGate>} />
        <Route path="inquiries" element={<GuideGate><Lazy><GuideInquiriesPage /></Lazy></GuideGate>} />
        <Route path="clients" element={<GuideGate><Lazy><GuideClientsPage /></Lazy></GuideGate>} />
        <Route path="stats" element={<GuideGate><Lazy><GuideStatsPage /></Lazy></GuideGate>} />
        <Route path="more" element={<GuideGate><Lazy><GuideMorePage /></Lazy></GuideGate>} />
      </Route>
    </>
  )
}

export function svitPublicRoutes() {
  return (
    <>
      <Route index element={<Lazy><GuidesHomePage /></Lazy>} />
      <Route path="reviews" element={<Lazy><AllReviewsPage /></Lazy>} />
      <Route path="guides/countries/:countrySlug" element={<GuideCountryLegacyRedirect />} />
      <Route path="guides/countries" element={<Navigate to="/guides" replace />} />
      <Route path="guides/:countrySlug" element={<GuideCountryLegacyRedirect />} />
      <Route path="guides" element={<Lazy><GuidesListPage /></Lazy>} />
      <Route path="discover" element={<ExternalRedirect to={servicesUrl('/')} />} />
      <Route path="provider/:slug" element={<PortalHomeRedirect />} />
      <Route path="jobs" element={<PortalHomeRedirect />} />
      <Route path="places" element={<PortalHomeRedirect />} />
      <Route path="help" element={<PortalHomeRedirect />} />
      <Route path="looking" element={<PortalHomeRedirect />} />
      <Route path="ukrainians-in/:citySlug" element={<Lazy><SeoCityPage /></Lazy>} />
      <Route path="search" element={<Lazy><SearchPage /></Lazy>} />
      <Route path="favorites" element={<Lazy><FavoritesPage /></Lazy>} />
      <Route path="map" element={<Navigate to="/countries" replace />} />
      <Route path="city/:slug" element={<Lazy><CityPage /></Lazy>} />
      <Route path="countries/:countrySlug" element={<Lazy><CountryExcursionsPage /></Lazy>} />
      <Route path="countries" element={<Lazy><CountriesPage /></Lazy>} />
      <Route path="guide/:slug" element={<Lazy><GuidePage /></Lazy>} />
      <Route path="excursions" element={<Navigate to="/search" replace />} />
      <Route path="excursion/:slug" element={<Lazy><ExcursionPage /></Lazy>} />
      <Route path="tours" element={<Lazy><ToursCatalogPage /></Lazy>} />
      <Route path="tours/:categorySlug" element={<Lazy><ToursCatalogPage /></Lazy>} />
      <Route path="tour/:slug" element={<Lazy><TourPage /></Lazy>} />
      <Route path="journal" element={<Lazy><JournalListPage /></Lazy>} />
      <Route path="journal/:slug" element={<Lazy><JournalArticlePage /></Lazy>} />
      <Route path="info" element={<Lazy><InfoHubPage /></Lazy>} />
      <Route path="info/:category" element={<Lazy><InfoHubPage /></Lazy>} />
      <Route path="info/:category/:slug" element={<Lazy><InfoArticlePage /></Lazy>} />
      <Route path="forums" element={<Lazy><ForumIndexPage /></Lazy>} />
      <Route path="forums/:slug" element={<Lazy><ForumBoardPage /></Lazy>} />
      <Route path="forums/:slug/:topicId" element={<Lazy><ForumTopicPage /></Lazy>} />
      <Route path="about" element={<Lazy><AboutPage /></Lazy>} />
      <Route path="login" element={<Lazy><LoginPage /></Lazy>} />
      <Route path="register" element={<Lazy><RegisterChoicePage /></Lazy>} />
      <Route path="register/traveler" element={<Lazy><RegisterTouristPage /></Lazy>} />
      <Route path="register/guide" element={<Lazy><RegisterGuidePage /></Lazy>} />
      <Route path="register/organizer" element={<Lazy><RegisterOrganizerPage /></Lazy>} />
      <Route path="forgot-password" element={<Lazy><ForgotPasswordPage /></Lazy>} />
      <Route path="reset-password" element={<Lazy><ResetPasswordPage /></Lazy>} />
      <Route path="legal/:slug" element={<Lazy><LegalDocumentPage /></Lazy>} />
    </>
  )
}

export function svitAdminRoutes() {
  return (
    <>
      <Route path="/admin" element={<RoleGate role="ROLE_ADMIN"><Lazy><AdminPage /></Lazy></RoleGate>} />
      <Route path="/downloads" element={<RoleGate role="ROLE_ADMIN"><Lazy><DeployPage /></Lazy></RoleGate>} />
      <Route path="/deploy" element={<Navigate to="/downloads?app=web-prod-2026" replace />} />
      <Route path="/moderator" element={<RoleGate role="ROLE_MODERATOR"><Lazy><ModeratorPage /></Lazy></RoleGate>} />
    </>
  )
}
