import type { ReactNode } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { toursApi } from '@gaido/api-client/api/tours'

function MapIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden>
      <path strokeLinecap="round" strokeLinejoin="round" d="M12 21s7-5.4 7-11a7 7 0 1 0-14 0c0 5.6 7 11 7 11z" />
      <circle cx="12" cy="10" r="2.2" />
    </svg>
  )
}

function SuitcaseIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden>
      <rect x="3.5" y="8" width="17" height="12" rx="2" />
      <path strokeLinecap="round" d="M8 8V6.5A2.5 2.5 0 0 1 10.5 4h3A2.5 2.5 0 0 1 16 6.5V8" />
      <path strokeLinecap="round" d="M12 12v4" />
    </svg>
  )
}

export default function MyProfilesNav() {
  const { pathname } = useLocation()
  const accountQ = useQuery({
    queryKey: ['organizer-account'],
    queryFn: () => toursApi.account(),
    staleTime: 60_000,
    retry: false,
  })
  const onExcursions = pathname.startsWith('/account/guide/excursions')
  const onTours = pathname.startsWith('/account/tours')
  const toursTo = accountQ.data && !accountQ.data.organizer ? '/account/tours/profile' : '/account/tours'

  return (
    <div className="my-2 rounded-[18px] bg-[#F1F4F5] p-2.5">
      <p className="px-1 pb-2 text-[11px] font-semibold tracking-wide text-stone-500 uppercase">Мої профілі</p>
      <div className="flex flex-col gap-1.5">
        <ProfileBtn
          to="/account/guide/excursions"
          title="Мої екскурсії"
          hint="Профіль гіда"
          active={onExcursions}
          icon={<MapIcon />}
          tone="teal"
        />
        <ProfileBtn
          to={toursTo}
          title="Мої тури"
          hint="Профіль організатора турів"
          active={onTours}
          icon={<SuitcaseIcon />}
          tone="orange"
        />
      </div>
    </div>
  )
}

function ProfileBtn({
  to,
  title,
  hint,
  active,
  icon,
  tone,
}: {
  to: string
  title: string
  hint: string
  active: boolean
  icon: ReactNode
  tone: 'teal' | 'orange'
}) {
  const square = tone === 'teal' ? 'bg-teal' : 'bg-orange-400'
  const idleIcon = tone === 'teal' ? 'bg-teal/15 text-teal' : 'bg-orange-100 text-orange-500'
  return (
    <Link
      to={to}
      aria-current={active ? 'page' : undefined}
      className={`flex min-h-11 items-center gap-3 rounded-2xl px-2.5 py-2.5 transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-teal ${
        active ? 'bg-[#111418] text-white' : 'bg-white text-ink hover:bg-white/80'
      }`}
    >
      <span className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-xl ${active ? `${square} text-white` : idleIcon}`} aria-hidden>
        {icon}
      </span>
      <span className="min-w-0">
        <span className="block text-[17px] font-bold leading-tight">{title}</span>
        <span className={`block text-[13px] leading-tight ${active ? 'text-white/70' : 'text-stone-500'}`}>{hint}</span>
      </span>
    </Link>
  )
}
