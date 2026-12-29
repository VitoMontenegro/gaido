import { Suspense, useState, type ReactNode } from 'react'
import { Navigate, Route, useLocation } from 'react-router-dom'
import { useHasRole } from '@gaido/api-client/hooks/useAuth'
import { RoleGate } from '@gaido/ui-primitives/RoleGate'
import ExternalRedirect from '@gaido/ui-primitives/ExternalRedirect'
import { lazyImport } from '@gaido/ui-primitives/lazyImport'
import { isAuthEntry, redirectToGuides } from '@gaido/site-urls/site'
import { pendingReturn } from './lib/returnTo'

export function Lazy({ children }: { children: ReactNode }) {
  return <Suspense fallback={<div className="container-site py-8 text-muted">Завантаження…</div>}>{children}</Suspense>
}

function GuidesCanonicalRedirect() {
  const location = useLocation()
  return <ExternalRedirect to={redirectToGuides(location.pathname, location.search, location.hash)} />
}

function AccountHomeRedirect() {
  const isCarrier = useHasRole('ROLE_CARRIER')
  const { search } = useLocation()
  // Адресу запамʼятовуємо до переходу: кабінет стирає її, щойно відкриється.
  const [target] = useState(() => (isAuthEntry(search) ? pendingReturn() : null))
  return <Navigate to={target ?? (isCarrier ? '/account/rides' : '/account/bookings')} replace />
}

const HomePage = lazyImport(() => import('@gaido/transport/pages/HomePage'))
const SearchPage = lazyImport(() => import('@gaido/transport/pages/SearchPage'))
const CarriersPage = lazyImport(() => import('@gaido/transport/pages/CarriersPage'))
const CitiesPage = lazyImport(() => import('@gaido/transport/pages/CitiesPage'))
const CityHubPage = lazyImport(() => import('@gaido/transport/pages/CityHubPage'))
const RoutePage = lazyImport(() => import('@gaido/transport/pages/RoutePage'))
const RideDetailPage = lazyImport(() => import('@gaido/transport/pages/RideDetailPage'))
const ReviewsPage = lazyImport(() => import('@gaido/transport/pages/ReviewsPage'))
const LoginPage = lazyImport(() => import('@gaido/transport/pages/AuthPages'))
const RegisterChoicePage = lazyImport(() => import('@gaido/transport/pages/AuthPages').then((m) => ({ default: m.RegisterChoicePage })))
const RegisterPassengerPage = lazyImport(() => import('@gaido/transport/pages/AuthPages').then((m) => ({ default: m.RegisterPassengerPage })))
const RegisterDriverPage = lazyImport(() => import('@gaido/transport/pages/AuthPages').then((m) => ({ default: m.RegisterDriverPage })))
const ForgotPasswordPage = lazyImport(() => import('@gaido/transport/pages/AuthPages').then((m) => ({ default: m.ForgotPasswordPage })))
const ResetPasswordPage = lazyImport(() => import('@gaido/transport/pages/AuthPages').then((m) => ({ default: m.ResetPasswordPage })))
const LegalDocumentPage = lazyImport(() => import('@gaido/transport/components/LegalDocumentPage'))
const RidesAccountPage = lazyImport(() => import('@gaido/transport/pages/account/RidesAccountPage'))
const CarrierAccountPage = lazyImport(() => import('@gaido/transport/pages/account/CarrierAccountPage'))
const CarrierProfilePage = lazyImport(() => import('@gaido/transport/pages/CarrierProfilePage'))
const VehiclesAccountPage = lazyImport(() => import('@gaido/transport/pages/account/VehiclesAccountPage'))
const DocumentsAccountPage = lazyImport(() => import('@gaido/transport/pages/account/DocumentsAccountPage'))
const SettingsAccountPage = lazyImport(() => import('@gaido/transport/pages/account/SettingsAccountPage'))
const BookingsAccountPage = lazyImport(() => import('@gaido/transport/pages/account/BookingsAccountPage'))
const CarrierBillingPage = lazyImport(() => import('@gaido/transport/pages/account/CarrierBillingPage'))
const AdminPage = lazyImport(() => import('@gaido/portal-shell/pages/AdminPages').then((m) => ({ default: m.default })))
const ModeratorPage = lazyImport(() => import('@gaido/portal-shell/pages/AdminPages').then((m) => ({ default: m.ModeratorPage })))
const DeployPage = lazyImport(() => import('@gaido/portal-shell/pages/DeployPage'))

export function transportPublicRoutes() {
  return (
    <>
      <Route index element={<Lazy><HomePage /></Lazy>} />
      <Route path="search" element={<Lazy><SearchPage /></Lazy>} />
      <Route path="carriers" element={<Lazy><CarriersPage /></Lazy>} />
      <Route path="carriers/:slug" element={<Lazy><CarrierProfilePage /></Lazy>} />
      <Route path="cities" element={<Lazy><CitiesPage /></Lazy>} />
      <Route path="cities/:slug" element={<Lazy><CityHubPage /></Lazy>} />
      <Route path="routes/:fromSlug/:toSlug" element={<Lazy><RoutePage /></Lazy>} />
      <Route path="rides/:id" element={<Lazy><RideDetailPage /></Lazy>} />
      <Route path="reviews" element={<Lazy><ReviewsPage /></Lazy>} />
      <Route path="login" element={<Lazy><LoginPage /></Lazy>} />
      <Route path="register" element={<Lazy><RegisterChoicePage /></Lazy>} />
      <Route path="register/passenger" element={<Lazy><RegisterPassengerPage /></Lazy>} />
      <Route path="register/driver" element={<Lazy><RegisterDriverPage /></Lazy>} />
      <Route path="forgot-password" element={<Lazy><ForgotPasswordPage /></Lazy>} />
      <Route path="reset-password" element={<Lazy><ResetPasswordPage /></Lazy>} />
      <Route path="guides/*" element={<GuidesCanonicalRedirect />} />
      <Route path="guide/:slug" element={<GuidesCanonicalRedirect />} />
      <Route path="map" element={<GuidesCanonicalRedirect />} />
      <Route path="journal/*" element={<GuidesCanonicalRedirect />} />
      <Route path="excursion/:slug" element={<GuidesCanonicalRedirect />} />
      <Route path="legal/:slug" element={<Lazy><LegalDocumentPage /></Lazy>} />
    </>
  )
}

export function transportAccountRoutes() {
  return (
    <>
      <Route path="/account/rides/*" element={<Lazy><RidesAccountPage /></Lazy>} />
      <Route path="/account/bookings/*" element={<Lazy><BookingsAccountPage /></Lazy>} />
      <Route path="/account/carrier/billing/*" element={<Lazy><CarrierBillingPage /></Lazy>} />
      <Route path="/account/carrier/*" element={<Lazy><CarrierAccountPage /></Lazy>} />
      <Route path="/account/vehicles" element={<Lazy><VehiclesAccountPage /></Lazy>} />
      <Route path="/account/documents" element={<Lazy><DocumentsAccountPage /></Lazy>} />
      <Route path="/account/settings" element={<Lazy><SettingsAccountPage /></Lazy>} />
      <Route path="/account" element={<AccountHomeRedirect />} />
    </>
  )
}

export function transportAdminRoutes() {
  return (
    <>
      <Route path="/admin" element={<RoleGate role="ROLE_ADMIN"><Lazy><AdminPage /></Lazy></RoleGate>} />
      <Route path="/downloads" element={<RoleGate role="ROLE_ADMIN"><Lazy><DeployPage /></Lazy></RoleGate>} />
      <Route path="/deploy" element={<Navigate to="/downloads?app=web-prod-2026" replace />} />
      <Route path="/moderator" element={<RoleGate role="ROLE_MODERATOR"><Lazy><ModeratorPage /></Lazy></RoleGate>} />
    </>
  )
}
