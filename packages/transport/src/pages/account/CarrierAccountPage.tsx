import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { carrierApi } from '@gaido/api-client/api/carrier'
import { formatApiError } from '@gaido/api-client/api/http'
import { transportApi } from '@gaido/api-client/api/transport'
import type { CarrierAccount, CarrierContactChannel, CarrierProfileInput, CarrierType } from '@gaido/api-client/api/types/carrier'
import { pageTitle } from '@gaido/site-urls/brand'
import CitySelect from '../../components/CitySelect'
import { carrierTypeNames, contactNames } from '../../lib/carrierLabels'
import { Seo } from '../../lib/seo'

const types: CarrierType[] = ['private', 'fop', 'company']

const contactHints: Record<CarrierContactChannel, string> = {
  phone: '+380501234567',
  email: 'name@example.com',
  telegram: '@username або t.me/username',
  whatsapp: '+380501234567',
  viber: '+380501234567',
}

function profileToInput(data?: CarrierAccount | null): CarrierProfileInput {
  const p = data?.profile
  const hint = data?.identity_hint
  return {
    carrier_type: p?.carrier_type === 'individual' ? 'private' : (p?.carrier_type ?? 'private'),
    display_name: p?.display_name || hint?.display_name || p?.contact_person || '',
    about: p?.about || '',
    base_city_id: p?.base_city_id,
    experience_years: p?.experience_years ?? 0,
    experience_months: p?.experience_months ?? 0,
    phone: p?.phone || '',
    email: p?.email || '',
    telegram: p?.telegram || '',
    whatsapp: p?.whatsapp || '',
    viber: p?.viber || '',
  }
}

export default function CarrierAccountPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const location = useLocation()
  const nextPath = (location.state as { next?: string } | null)?.next
  const { data, isLoading, isError, error } = useQuery({
    queryKey: ['carrier-account'],
    queryFn: () => carrierApi.account(),
  })
  const { data: rides } = useQuery({
    queryKey: ['my-transport-rides'],
    queryFn: () => transportApi.myRides(),
    enabled: Boolean(data?.profile),
  })
  const [edits, setEdits] = useState<Partial<CarrierProfileInput>>({})
  const [saved, setSaved] = useState(false)

  const form: CarrierProfileInput = { ...profileToInput(data), ...edits }
  const patch = (next: Partial<CarrierProfileInput>) => {
    setSaved(false)
    setEdits((prev) => ({ ...prev, ...next }))
  }

  const save = useMutation({
    mutationFn: () => carrierApi.saveProfile(form),
    onSuccess: async () => {
      setEdits({})
      setSaved(true)
      await qc.invalidateQueries({ queryKey: ['carrier-account'] })
      await qc.invalidateQueries({ queryKey: ['me'] })
      if (nextPath?.startsWith('/account/')) navigate(nextPath)
    },
  })

  if (isLoading) return <p className="text-muted">Завантаження…</p>
  if (isError) {
    return <p className="text-sm text-red-600">{error instanceof Error ? error.message : 'Не вдалося завантажити профіль'}</p>
  }

  const profile = data?.profile
  const slug = profile?.website_slug || data?.website_slug
  const missing = data?.missing ?? []
  const steps = [
    { done: Boolean(profile) && missing.length === 0, label: 'Заповніть профіль і пʼять контактів' },
    { done: Boolean(data?.vehicles?.length), label: 'Додайте транспорт', to: '/account/vehicles' },
    { done: Boolean(rides?.items.length), label: 'Створіть рейс', to: '/account/rides/new' },
  ]

  return (
    <form
      className="mx-auto max-w-2xl space-y-6"
      onSubmit={(e) => {
        e.preventDefault()
        save.mutate()
      }}
    >
      <Seo title={pageTitle('Мій профіль')} path="/account/carrier" noIndex />
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h1 className="section-title-sm">Мій профіль</h1>
        {slug && profile && (
          <Link to={`/carriers/${slug}`} className="text-sm text-teal-deep hover:underline">
            Публічний профіль →
          </Link>
        )}
      </div>

      {(!data?.vehicles?.length || !rides?.items.length || missing.length > 0) && (
        <section className="card space-y-2 p-5">
          <h2 className="font-medium">З чого почати</h2>
          <ol className="space-y-1 text-sm">
            {steps.map((step, i) => (
              <li key={step.label}>
                {step.done ? '✓' : `${i + 1}.`}{' '}
                {step.to && profile && !step.done ? (
                  <Link to={step.to} className="text-brand-700 hover:underline">
                    {step.label}
                  </Link>
                ) : (
                  step.label
                )}
              </li>
            ))}
          </ol>
        </section>
      )}

      <section className="card space-y-4 p-5">
        <fieldset className="space-y-2">
          <legend className="font-medium">Статус *</legend>
          <div className="grid gap-2 sm:grid-cols-3">
            {types.map((type) => (
              <label
                key={type}
                className={`flex min-h-11 cursor-pointer items-center gap-2 rounded-lg border p-3 text-sm ${form.carrier_type === type ? 'border-teal-deep bg-tint' : 'border-border transition-colors hover:bg-tint'}`}
              >
                <input type="radio" name="carrier_type" checked={form.carrier_type === type} onChange={() => patch({ carrier_type: type })} />
                {carrierTypeNames[type]}
              </label>
            ))}
          </div>
        </fieldset>
        <label className="block space-y-1 text-sm">
          <span>Імʼя або назва *</span>
          <input className="input" required value={form.display_name || ''} onChange={(e) => patch({ display_name: e.target.value })} />
        </label>
        <fieldset className="space-y-1 text-sm">
          <legend>Досвід перевезень *</legend>
          <div className="grid grid-cols-2 gap-3">
            <label className="space-y-1">
              <span className="text-muted">Років</span>
              <input className="input" type="number" min={0} max={80} value={form.experience_years ?? 0} onChange={(e) => patch({ experience_years: Number(e.target.value) })} />
            </label>
            <label className="space-y-1">
              <span className="text-muted">Місяців</span>
              <input className="input" type="number" min={0} max={11} value={form.experience_months ?? 0} onChange={(e) => patch({ experience_months: Number(e.target.value) })} />
            </label>
          </div>
        </fieldset>
        <label className="block space-y-1 text-sm">
          <span>Про перевізника</span>
          <textarea className="input min-h-24" value={form.about || ''} onChange={(e) => patch({ about: e.target.value })} />
        </label>
        <CitySelect label="Базове місто" value={form.base_city_id} onChange={(id: number) => patch({ base_city_id: id })} />
      </section>

      <section className="card space-y-4 p-5">
        <div>
          <h2 className="font-medium">Контакти</h2>
          <p className="text-sm text-muted">Усі пʼять каналів потрібні для публікації рейсу. Незаповнений профіль можна зберегти.</p>
        </div>
        <div className="grid gap-3 sm:grid-cols-2">
          {(Object.keys(contactNames) as CarrierContactChannel[]).map((key) => (
            <div key={key} className="space-y-1 text-sm">
              <label className="block space-y-1">
                <span>{contactNames[key]} *</span>
                <input
                  className="input"
                  type={key === 'email' ? 'email' : key === 'telegram' ? 'text' : 'tel'}
                  placeholder={contactHints[key]}
                  value={form[key] || ''}
                  onChange={(e) => patch({ [key]: e.target.value })}
                />
              </label>
              {(key === 'whatsapp' || key === 'viber') && form.phone && form[key] !== form.phone && (
                <button type="button" className="min-h-11 text-brand-700 hover:underline" onClick={() => patch({ [key]: form.phone })}>
                  Підставити основний номер
                </button>
              )}
            </div>
          ))}
        </div>
        <div className="space-y-1 rounded-lg bg-sand-100 p-3 text-sm">
          <p>
            <strong>Бачать усі:</strong> імʼя або назву, статус, досвід, опис, базове місто, транспорт і фото.
          </p>
          <p>
            <strong>Лише після входу на сайт:</strong> телефон, email, Telegram, WhatsApp і Viber.
          </p>
          <p className="text-muted">Це ваші контакти. Технічна підтримка Gaido UA має окремі.</p>
        </div>
      </section>

      {save.isError && (
        <p className="text-sm text-red-600" role="alert">
          {formatApiError(save.error)}
        </p>
      )}
      {saved && (
        <p className="text-sm text-green-800" role="status">
          Профіль збережено.
        </p>
      )}
      <button type="submit" className="btn-accent" disabled={save.isPending || !form.display_name?.trim()}>
        Зберегти профіль
      </button>
    </form>
  )
}
