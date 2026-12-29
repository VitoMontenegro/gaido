import { Suspense, type ReactNode } from 'react'
import { Navigate, Route, useLocation, useSearchParams } from 'react-router-dom'
import ExternalRedirect from '@gaido/ui-primitives/ExternalRedirect'
import { lazyImport } from '@gaido/ui-primitives/lazyImport'
import { RoleGate } from '@gaido/ui-primitives/RoleGate'
import { redirectToGuides } from '@gaido/site-urls/site'
import { CATALOG_PATH, legacyHomeHref } from './lib/catalogUrl'

export function PageFallback() {
  return (
    <div className="container-site py-8">
      <div className="h-9 w-64 max-w-full animate-pulse rounded bg-sand-100" aria-label="Завантаження" />
    </div>
  )
}

export function Lazy({ children }: { children: ReactNode }) {
  return <Suspense fallback={<PageFallback />}>{children}</Suspense>
}

/** Стара адреса /discover?…; повне завантаження перехоплює ще middleware. */
function DiscoverRedirect() {
  const [params] = useSearchParams()
  return <Navigate to={legacyHomeHref(params) ?? CATALOG_PATH} replace />
}

/** До появи /katalog головна сама була каталогом: старі адреси з фільтрами ведемо туди. */
function Home() {
  const [params] = useSearchParams()
  const legacy = legacyHomeHref(params)
  return legacy ? <Navigate to={legacy} replace /> : <Lazy><HomePage /></Lazy>
}

function GuidesCanonicalRedirect() {
  const location = useLocation()
  return <ExternalRedirect to={redirectToGuides(location.pathname, location.search, location.hash)} />
}

const HomePage = lazyImport(() => import('@gaido/discover/pages/HomePage'))
const CatalogPage = lazyImport(() => import('@gaido/discover/pages/CatalogPage'))
const NotFoundPage = lazyImport(() => import('@gaido/discover/pages/NotFoundPage'))
const ProviderPage = lazyImport(() => import('@gaido/discover/pages/ProviderPage'))
const ReviewsPage = lazyImport(() => import('@gaido/discover/pages/ReviewsPage'))
const VacanciesPage = lazyImport(() => import('@gaido/discover/pages/VacanciesPage'))
const VacancyPage = lazyImport(() => import('@gaido/discover/pages/VacancyPage'))
const ForumPage = lazyImport(() => import('@gaido/discover/pages/ForumPage'))
const ForumRulesPage = lazyImport(() => import('@gaido/discover/pages/ForumRulesPage'))
const ClassifiedPage = lazyImport(() => import('@gaido/discover/pages/ClassifiedPage'))
const MyClassifiedsPage = lazyImport(() => import('@gaido/discover/pages/account/MyClassifiedsPage'))
const ClassifiedFormPage = lazyImport(() => import('@gaido/discover/pages/account/ClassifiedFormPage'))
const ProviderAccountPage = lazyImport(() => import('@gaido/discover/pages/provider/ProviderAccountPage'))
const LoginPage = lazyImport(() => import('@gaido/discover/pages/AuthPages').then((m) => ({ default: m.default })))
const RegisterChoicePage = lazyImport(() => import('@gaido/discover/pages/AuthPages').then((m) => ({ default: m.RegisterChoicePage })))
const RegisterUserPage = lazyImport(() => import('@gaido/discover/pages/AuthPages').then((m) => ({ default: m.RegisterUserPage })))
const RegisterProviderPage = lazyImport(() => import('@gaido/discover/pages/AuthPages').then((m) => ({ default: m.RegisterProviderPage })))
const ForgotPasswordPage = lazyImport(() => import('@gaido/discover/pages/AuthPages').then((m) => ({ default: m.ForgotPasswordPage })))
const ResetPasswordPage = lazyImport(() => import('@gaido/discover/pages/AuthPages').then((m) => ({ default: m.ResetPasswordPage })))
const LegalDocumentPage = lazyImport(() => import('@gaido/discover/components/LegalDocumentPage'))
const AccountPage = lazyImport(() => import('@gaido/discover/pages/AccountPages').then((m) => ({ default: m.default })))
const FavoritesPage = lazyImport(() => import('@gaido/discover/pages/AccountPages').then((m) => ({ default: m.FavoritesPage })))
const SettingsPage = lazyImport(() => import('@gaido/discover/pages/AccountPages').then((m) => ({ default: m.SettingsPage })))
const AdminPage = lazyImport(() => import('@gaido/portal-shell/pages/AdminPages').then((m) => ({ default: m.default })))
const ModeratorPage = lazyImport(() => import('@gaido/portal-shell/pages/AdminPages').then((m) => ({ default: m.ModeratorPage })))
const DeployPage = lazyImport(() => import('@gaido/portal-shell/pages/DeployPage'))

export function discoverPublicRoutes() {
  return (
    <>
      <Route index element={<Home />} />
      <Route path="katalog" element={<Lazy><CatalogPage /></Lazy>} />
      <Route path="discover" element={<DiscoverRedirect />} />
      <Route path="provider/:slug" element={<Lazy><ProviderPage /></Lazy>} />
      <Route path="vidhuky" element={<Lazy><ReviewsPage /></Lazy>} />
      <Route path="vakansii" element={<Lazy><VacanciesPage /></Lazy>} />
      <Route path="vakansii/:ref" element={<Lazy><VacancyPage /></Lazy>} />
      <Route path="forum" element={<Lazy><ForumPage /></Lazy>} />
      <Route path="forum/pravyla" element={<Lazy><ForumRulesPage /></Lazy>} />
      <Route path="forum/ogoloshennia/:ref" element={<Lazy><ClassifiedPage /></Lazy>} />
      <Route path="forum/:rubric" element={<Lazy><ForumPage /></Lazy>} />
      <Route path="forum/*" element={<Lazy><NotFoundPage /></Lazy>} />
      <Route path="login" element={<Lazy><LoginPage /></Lazy>} />
      <Route path="register" element={<Lazy><RegisterChoicePage /></Lazy>} />
      <Route path="register/user" element={<Lazy><RegisterUserPage /></Lazy>} />
      <Route path="register/provider" element={<Lazy><RegisterProviderPage /></Lazy>} />
      <Route path="forgot-password" element={<Lazy><ForgotPasswordPage /></Lazy>} />
      <Route path="reset-password" element={<Lazy><ResetPasswordPage /></Lazy>} />
      <Route path="legal/privacy" element={<Lazy><LegalDocumentPage /></Lazy>} />
      <Route path="legal/site-rules" element={<Lazy><LegalDocumentPage /></Lazy>} />
      <Route path="legal/placement-rules" element={<Lazy><LegalDocumentPage /></Lazy>} />
      <Route path="guides/*" element={<GuidesCanonicalRedirect />} />
      <Route path="guide/:slug" element={<GuidesCanonicalRedirect />} />
      <Route path="search" element={<GuidesCanonicalRedirect />} />
      <Route path="map" element={<GuidesCanonicalRedirect />} />
      <Route path="journal/*" element={<GuidesCanonicalRedirect />} />
      <Route path="excursion/:slug" element={<GuidesCanonicalRedirect />} />
      <Route path=":category" element={<Lazy><CatalogPage /></Lazy>} />
      <Route path=":category/:city" element={<Lazy><CatalogPage /></Lazy>} />
      <Route path="*" element={<Lazy><NotFoundPage /></Lazy>} />
    </>
  )
}

export function discoverAccountRoutes() {
  return (
    <>
      <Route path="/account" element={<Lazy><AccountPage /></Lazy>} />
      <Route path="/account/favorites" element={<Lazy><FavoritesPage /></Lazy>} />
      <Route path="/account/settings" element={<Lazy><SettingsPage /></Lazy>} />
      <Route path="/account/provider" element={<Lazy><ProviderAccountPage /></Lazy>} />
      <Route path="/account/ogoloshennia" element={<Lazy><MyClassifiedsPage /></Lazy>} />
      <Route path="/account/ogoloshennia/nove" element={<Lazy><ClassifiedFormPage /></Lazy>} />
      <Route path="/account/ogoloshennia/:id" element={<Lazy><ClassifiedFormPage /></Lazy>} />
    </>
  )
}

export function discoverAdminRoutes() {
  return (
    <>
      <Route path="/admin" element={<RoleGate role="ROLE_ADMIN"><Lazy><AdminPage /></Lazy></RoleGate>} />
      <Route path="/downloads" element={<RoleGate role="ROLE_ADMIN"><Lazy><DeployPage /></Lazy></RoleGate>} />
      <Route path="/deploy" element={<Navigate to="/downloads?app=web-prod-2026" replace />} />
      <Route path="/moderator" element={<RoleGate role="ROLE_MODERATOR"><Lazy><ModeratorPage /></Lazy></RoleGate>} />
    </>
  )
}
