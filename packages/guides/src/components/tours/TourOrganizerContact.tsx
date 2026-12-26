import { useEffect, useRef, useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { resolveMediaUrl } from '@gaido/api-client/api/http'
import RevealContactsButton from '@gaido/ui-primitives/RevealContactsButton'
import { toursApi, type TourDeparture, type TourDetail, type TourInquiryMessage } from '@gaido/api-client/api/tours'
import { useMe } from '@gaido/api-client/hooks/useAuth'
import { useRevealContacts } from '@gaido/api-client/hooks/useRevealContacts'
import { funnelSessionKey } from '../../lib/funnelSession'
import { emailHref, telegramHref, viberHref, whatsappHref } from '../../lib/guideContactLinks'
import { formatDate, tourDays, tourPrice } from '../../lib/tours'

export type ContactMenu = 'closed' | 'options' | 'contacts' | 'chat'

function trackContact(tourId: number, channel: string) {
  void toursApi.trackContact({ tour_id: tourId, channel, session_key: funnelSessionKey() })
}

function chatPrefill(tour: TourDetail, departure?: TourDeparture) {
  const date = departure ? formatDate(departure.start_date, { day: 'numeric', month: 'long', year: 'numeric' }) : ''
  return date
    ? `Вітаю! Мене цікавить тур «${tour.title}», заїзд ${date}. Чи є вільні місця?`
    : `Вітаю! Мене цікавить тур «${tour.title}». Чи є вільні місця?`
}

function ContactOptions({
  tourId,
  title,
  hasDirect,
  menu,
  setMenu,
}: {
  tourId: number
  title: string
  hasDirect: boolean
  menu: ContactMenu
  setMenu: (m: ContactMenu | ((prev: ContactMenu) => ContactMenu)) => void
}) {
  const { contacts, loading, error, reveal } = useRevealContacts('tour', tourId)
  if (menu === 'contacts') {
    if (!contacts) {
      return (
        <div className="space-y-3 p-3">
          <button type="button" className="min-h-11 text-sm text-teal hover:underline" onClick={() => setMenu('options')}>
            ← Назад
          </button>
          <RevealContactsButton loading={loading} error={error} onClick={reveal} />
        </div>
      )
    }
    return <DirectContacts tourId={tourId} title={title} contacts={contacts} onBack={() => setMenu('options')} />
  }
  return (
    <>
      <button
        type="button"
        className="flex min-h-11 w-full items-start gap-3 rounded-xl px-3 py-3 text-left hover:bg-sand-50"
        onClick={() => setMenu('chat')}
      >
        <span className="mt-0.5 text-teal" aria-hidden>
          <ChatIcon />
        </span>
        <span>
          <span className="block font-semibold">Почати чат з організатором</span>
          <span className="text-sm text-stone-500">Листування тут, на сайті</span>
        </span>
      </button>
      {hasDirect && (
        <button
          type="button"
          className="flex min-h-11 w-full items-start gap-3 rounded-xl px-3 py-3 text-left hover:bg-sand-50"
          onClick={() => {
            setMenu('contacts')
            reveal()
          }}
        >
          <span className="mt-0.5 text-orange-400" aria-hidden>
            ☎
          </span>
          <span>
            <span className="block font-semibold">Прямі контакти організатора</span>
            <span className="text-sm text-stone-500">Viber, WhatsApp, Telegram, E-mail</span>
          </span>
        </button>
      )}
    </>
  )
}

export default function TourOrganizerContact({
  tour,
  departures,
  pickedDepartureId,
  ownTour,
  menu: menuProp,
  onMenuChange,
  host,
}: {
  tour: TourDetail
  departures: TourDeparture[]
  pickedDepartureId?: number
  ownTour?: boolean
  menu?: ContactMenu
  onMenuChange?: (m: ContactMenu) => void
  host?: boolean
}) {
  const [internalMenu, setInternalMenu] = useState<ContactMenu>('closed')
  const menu = menuProp ?? internalMenu
  const setMenu = (next: ContactMenu | ((m: ContactMenu) => ContactMenu)) => {
    const value = typeof next === 'function' ? next(menu) : next
    onMenuChange?.(value)
    if (menuProp === undefined) setInternalMenu(value)
  }
  const org = tour.organizer
  const hasDirect = !!org?.contacts?.channels?.some((c) => c !== 'website')
  const logo = org?.logo_url ? resolveMediaUrl(org.logo_url) : ''
  const profileHref = org?.guide_slug ? `/guide/${org.guide_slug}` : undefined
  const open = menu === 'options' || menu === 'contacts'

  if (host) {
    return (
      <>
        {open && (
          <div className="lg:hidden">
            <button type="button" className="fixed inset-0 z-40 bg-ink/40" aria-label="Закрити" onClick={() => setMenu('closed')} />
            <div
              className="fixed inset-x-0 bottom-0 z-50 space-y-2 rounded-t-[28px] border border-border bg-white p-3 shadow-[0_-12px_40px_rgba(0,0,0,0.15)]"
              role="dialog"
              aria-modal="true"
              aria-labelledby="tour-contact-sheet-title"
              style={{ paddingBottom: 'max(0.75rem, env(safe-area-inset-bottom))' }}
            >
              <div className="mb-1 flex items-center justify-between">
                <p id="tour-contact-sheet-title" className="font-display text-base font-bold">
                  {menu === 'contacts' ? 'Контакти організатора' : 'Написати організатору'}
                </p>
                <button type="button" className="flex h-11 w-11 items-center justify-center rounded-full bg-sand-100 text-xl" aria-label="Закрити" onClick={() => setMenu('closed')}>
                  ×
                </button>
              </div>
              <ContactOptions tourId={tour.id} title={tour.title} hasDirect={hasDirect} menu={menu} setMenu={setMenu} />
            </div>
          </div>
        )}
        {menu === 'chat' && (
          <TourChatDrawer
            tour={tour}
            departures={departures}
            pickedDepartureId={pickedDepartureId}
            ownTour={ownTour}
            onClose={() => setMenu('closed')}
          />
        )}
      </>
    )
  }

  return (
    <div className="space-y-4">
      <div>
        <p className="font-display text-3xl font-bold text-teal">{tourPrice(tour.price, tour.currency)}</p>
        <p className="text-sm text-stone-500">за одного учасника · {tourDays(tour.duration_days)}</p>
      </div>
      {org && (
        <div className="flex items-center gap-3">
          <span className="h-12 w-12 overflow-hidden rounded-full bg-stone-200">
            {logo ? <img src={logo} alt="" className="h-full w-full object-cover" /> : null}
          </span>
          <div className="min-w-0">
            <p className="text-xs text-stone-500">Організатор туру</p>
            {profileHref ? (
              <Link to={profileHref} className="font-semibold text-ink hover:text-teal">
                {org.name}
              </Link>
            ) : (
              <p className="font-semibold">{org.name}</p>
            )}
          </div>
        </div>
      )}
      <div className="relative">
        <button
          type="button"
          className="btn-primary flex h-[60px] w-full items-center justify-between px-4"
          aria-expanded={menu === 'options' || menu === 'contacts'}
          onClick={() => setMenu((m) => (m === 'options' || m === 'contacts' ? 'closed' : 'options'))}
        >
          <span className="flex items-center gap-2">
            <ChatIcon />
            Написати організатору
          </span>
          <span aria-hidden className={`text-lg transition ${menu === 'options' || menu === 'contacts' ? 'rotate-180' : ''}`}>
            ▾
          </span>
        </button>
        {open && (
          <div className="mt-2 hidden space-y-2 rounded-2xl border border-border bg-white p-2 shadow-lg lg:block">
            <ContactOptions tourId={tour.id} title={tour.title} hasDirect={hasDirect} menu={menu} setMenu={setMenu} />
          </div>
        )}
      </div>
      <div className="rounded-xl border border-sand-200 bg-sand-50/70 p-3 text-xs text-stone-700">
        <p className="font-semibold text-ink">Оплата туру — напряму організатору</p>
        <p className="mt-1">
          Онлайн-оплати на сайті немає. Напишіть організатору в чат або напряму, щоб узгодити передоплату, спосіб і строки оплати.
        </p>
      </div>
    </div>
  )
}

function DirectContacts({
  tourId,
  title,
  contacts,
  onBack,
}: {
  tourId: number
  title: string
  contacts: { phone?: string; email?: string; telegram?: string; viber?: string; whatsapp?: string }
  onBack: () => void
}) {
  const items: { key: string; label: string; href: string; className: string }[] = []
  if (contacts.viber) {
    const href = viberHref(contacts.viber)
    if (href) items.push({ key: 'viber', label: 'Viber', href, className: 'bg-[#5B42D6] hover:bg-[#4C35BA] text-white' })
  }
  if (contacts.whatsapp) {
    const href = whatsappHref(contacts.whatsapp)
    if (href) items.push({ key: 'whatsapp', label: 'WhatsApp', href, className: 'bg-[#15803D] hover:bg-[#166534] text-white' })
  }
  if (contacts.telegram) {
    const href = telegramHref(contacts.telegram)
    if (href) items.push({ key: 'telegram', label: 'Telegram', href, className: 'bg-[#0B7BB5] hover:bg-[#096799] text-white' })
  }
  if (contacts.email) {
    items.push({
      key: 'email',
      label: 'E-mail',
      href: `${emailHref(contacts.email)}?subject=${encodeURIComponent(`Тур «${title}»`)}`,
      className: 'bg-stone-800 hover:bg-stone-900 text-white',
    })
  }
  return (
    <div className="space-y-3 p-1">
      <div className="flex items-center justify-between gap-2">
        <p className="text-sm font-semibold text-ink">Контакти організатора</p>
        <button type="button" className="min-h-11 px-1 text-sm text-teal hover:underline" onClick={onBack}>
          ← Назад
        </button>
      </div>
      <div className="grid grid-cols-2 gap-2">
        {items.map((it) => (
          <a
            key={it.key}
            href={it.href}
            target={it.key === 'email' ? undefined : '_blank'}
            rel={it.key === 'email' ? undefined : 'noopener noreferrer'}
            className={`flex h-[52px] min-h-11 items-center justify-center rounded-2xl text-sm font-semibold transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-teal ${it.className}`}
            onClick={() => trackContact(tourId, it.key)}
          >
            {it.label}
          </a>
        ))}
      </div>
      {contacts.phone && (
        <a href={`tel:${contacts.phone.replace(/[^\d+]/g, '')}`} className="flex min-h-11 items-center justify-center text-sm font-medium text-teal hover:underline" onClick={() => trackContact(tourId, 'phone')}>
          {contacts.phone}
        </a>
      )}
      <p className="text-xs text-stone-500">Показуються лише ті месенджери, які організатор вказав у профілі</p>
    </div>
  )
}

function TourChatDrawer({
  tour,
  departures,
  pickedDepartureId,
  ownTour,
  onClose,
}: {
  tour: TourDetail
  departures: TourDeparture[]
  pickedDepartureId?: number
  ownTour?: boolean
  onClose: () => void
}) {
  const { data: me, isLoading: meLoading } = useMe()
  const navigate = useNavigate()
  const location = useLocation()
  const qc = useQueryClient()
  const dep = departures.find((d) => d.id === pickedDepartureId) ?? departures[0]
  const [text, setText] = useState(chatPrefill(tour, pickedDepartureId ? dep : undefined))
  const [inquiryId, setInquiryId] = useState<number | null>(null)
  const bottom = useRef<HTMLDivElement>(null)
  const panelRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (!meLoading && !me) {
      const qs = new URLSearchParams(location.search)
      qs.set('openChat', '1')
      navigate('/login', { replace: false, state: { from: `${location.pathname}?${qs.toString()}` } })
    }
  }, [me, meLoading, navigate, location.pathname, location.search])

  const myChatQ = useQuery({
    queryKey: ['tour-my-chat', tour.id],
    queryFn: () => toursApi.myChat(tour.id),
    enabled: !!me && !ownTour,
  })

  useEffect(() => {
    const existingId = myChatQ.data?.inquiry?.id ?? null
    if (existingId && !inquiryId) {
      setInquiryId(existingId)
    }
  }, [myChatQ.data, inquiryId])

  useEffect(() => {
    const panel = panelRef.current
    const prevFocus = document.activeElement as HTMLElement | null
    const focusables = () =>
      Array.from(panel?.querySelectorAll<HTMLElement>('button:not([disabled]), [href], textarea:not([disabled]), input:not([disabled]), [tabindex]:not([tabindex="-1"])') ?? [])
    focusables()[0]?.focus()
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        onClose()
        return
      }
      if (e.key === 'Tab' && panel) {
        const list = focusables()
        if (!list.length) return
        const first = list[0]
        const last = list[list.length - 1]
        if (e.shiftKey && document.activeElement === first) {
          e.preventDefault()
          last.focus()
        } else if (!e.shiftKey && document.activeElement === last) {
          e.preventDefault()
          first.focus()
        }
      }
    }
    window.addEventListener('keydown', onKey)
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      window.removeEventListener('keydown', onKey)
      document.body.style.overflow = prev
      prevFocus?.focus()
    }
  }, [onClose])

  const messagesQ = useQuery({
    queryKey: ['tour-inquiry-messages', inquiryId],
    queryFn: () => toursApi.messages(inquiryId!),
    enabled: !!inquiryId,
    refetchInterval: 5_000,
  })
  const items = messagesQ.data?.items ?? []

  useEffect(() => {
    bottom.current?.scrollIntoView({ block: 'nearest' })
  }, [items.length])

  const send = useMutation({
    mutationFn: async () => {
      const body = text.trim()
      if (inquiryId) {
        const m = await toursApi.send(inquiryId, body)
        return { inquiryId, message: m, created: false }
      }
      const inq = await toursApi.createInquiry({
        tour_id: tour.id,
        departure_id: dep?.id,
        party_size: 1,
        chat_only: true,
        notes: body,
      })
      trackContact(tour.id, 'chat')
      return { inquiryId: inq.id, message: null as TourInquiryMessage | null, created: true }
    },
    onSuccess: ({ inquiryId: id, message, created }) => {
      setText('')
      if (created) {
        setInquiryId(id)
        void qc.invalidateQueries({ queryKey: ['tour-my-chat', tour.id] })
        void qc.invalidateQueries({ queryKey: ['tour-inquiry-messages', id] })
      } else if (message) {
        qc.setQueryData(['tour-inquiry-messages', id], (prev: { items: TourInquiryMessage[] } | undefined) => ({
          items: [...(prev?.items ?? items), message],
        }))
      }
    },
  })

  const org = tour.organizer
  const logo = org?.logo_url ? resolveMediaUrl(org.logo_url) : ''

  return (
    <div className="fixed inset-0 z-50" role="dialog" aria-modal="true" aria-labelledby="tour-chat-title">
      <button type="button" className="absolute inset-0 bg-ink/40" aria-label="Закрити" onClick={onClose} />
      <div ref={panelRef} className="absolute inset-y-0 right-0 flex w-full max-w-[440px] flex-col bg-white shadow-2xl">
        <header className="flex items-center gap-3 border-b border-divider px-4 py-3">
          <span className="h-10 w-10 overflow-hidden rounded-full bg-stone-200">
            {logo ? <img src={logo} alt="" className="h-full w-full object-cover" /> : null}
          </span>
          <div className="min-w-0 flex-1">
            <p id="tour-chat-title" className="truncate font-semibold">
              {org?.name || 'Організатор'}
            </p>
            <p className="text-xs text-stone-500">Організатор туру</p>
          </div>
          <button type="button" className="flex h-11 w-11 items-center justify-center rounded-full hover:bg-sand-50" aria-label="Закрити" onClick={onClose}>
            ×
          </button>
        </header>
        <div className="flex gap-3 border-b border-divider px-4 py-3">
          {tour.cover_image_url && (
            <img src={resolveMediaUrl(tour.cover_image_url)} alt="" className="h-16 w-20 rounded-xl object-cover" />
          )}
          <div className="min-w-0">
            <p className="line-clamp-2 text-sm font-medium">{tour.title}</p>
            {pickedDepartureId && dep && <p className="text-xs text-stone-500">{formatDate(dep.start_date, { day: 'numeric', month: 'long', year: 'numeric' })}</p>}
            <p className="text-sm font-semibold text-teal">{tourPrice(tour.price, tour.currency)}</p>
          </div>
        </div>
        <p className="bg-sand-50 px-4 py-2 text-xs text-stone-600">Онлайн-оплати на сайті немає. Тут можна узгодити передоплату, спосіб і строки оплати.</p>
        <div className="min-h-0 flex-1 space-y-2 overflow-y-auto px-4 py-3">
          {ownTour && <p className="text-sm text-stone-500">Це ваш тур — чат з собою не потрібен.</p>}
          {send.isError && <p className="text-sm text-red-600">Не вдалося надіслати повідомлення. Спробуйте ще раз.</p>}
          {items
            .filter((m) => m.kind !== 'system')
            .map((m) => (
              <div key={m.id} className={`max-w-[85%] rounded-2xl px-3 py-2 text-sm ${m.author_role === 'tourist' ? 'ml-auto bg-teal text-white' : 'bg-sand-100 text-ink'}`}>
                {m.body}
              </div>
            ))}
          <div ref={bottom} />
        </div>
        <form
          className="border-t border-divider p-3"
          onSubmit={(e) => {
            e.preventDefault()
            if (!text.trim() || !me || ownTour || send.isPending) return
            send.mutate()
          }}
        >
          <textarea
            className="input min-h-20"
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder="Повідомлення"
            disabled={!me || ownTour || myChatQ.isLoading}
          />
          <button type="submit" className="btn-primary mt-2 min-h-11 w-full" disabled={!me || !text.trim() || send.isPending || ownTour || myChatQ.isLoading}>
            {send.isPending ? 'Надсилаємо…' : 'Надіслати'}
          </button>
        </form>
      </div>
    </div>
  )
}

function ChatIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden>
      <path strokeLinecap="round" strokeLinejoin="round" d="M4 12a8 8 0 0 1 8-8h0a8 8 0 0 1 8 8v5.5a1.5 1.5 0 0 1-1.5 1.5H9l-4 3v-3A1.5 1.5 0 0 1 3.5 17.5 8 8 0 0 1 4 12z" />
    </svg>
  )
}
