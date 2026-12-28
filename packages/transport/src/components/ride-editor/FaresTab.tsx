import type { TransportPriceUnit } from '@gaido/api-client/api/types/transport'
import { allowedPairs, type FareForm, pairLabel, type RideForm } from '../../lib/rideEditor'
import { fareUnitNames, PRICE_ON_REQUEST } from '../../lib/tripFormat'
import { FieldError, invalid } from './fields'

const CURRENCIES = ['EUR', 'UAH', 'PLN', 'USD']

type Props = {
  form: RideForm
  /** Ділянки, які вже були в збереженому рейсі; undefined — рейс ще не зберігали. */
  savedPairs?: Set<string>
  errors: Record<string, string>
  update: (change: (form: RideForm) => RideForm) => void
}

export default function FaresTab({ form, savedPairs, errors, update }: Props) {
  const pairs = allowedPairs(form.stops)
  const active = new Set(pairs.map((p) => p.key))
  const dropped = Object.entries(form.fares).filter(([key, f]) => !active.has(key) && !f.ask && f.amount.trim())
  const last = Object.values(form.fares).at(-1)

  if (!pairs.length) return <p className="text-muted">Спершу оберіть міста на вкладці «Маршрут».</p>

  return (
    <div className="space-y-4">
      <p className="text-sm text-muted">Вкажіть ціну для кожної ділянки або залиште «{PRICE_ON_REQUEST}». Без ціни ділянка все одно доступна для пошуку.</p>
      {dropped.length > 0 && (
        <div role="status" className="rounded-xl bg-amber-50 p-4 text-sm text-amber-900">
          <p className="font-medium">Ці тарифи більше не діють і зникнуть після збереження:</p>
          <ul className="list-disc pl-5">
            {dropped.map(([key, f]) => <li key={key}>{f.label} — {f.amount} {f.currency}</li>)}
          </ul>
        </div>
      )}
      <ul className="space-y-3">
        {pairs.map(({ from, to, key }) => {
          const fare: FareForm = form.fares[key] ?? { ask: true, amount: '', currency: last?.currency ?? 'EUR', unit: last?.unit ?? 'seat', label: '' }
          const set = (patch: Partial<FareForm>) =>
            update((f) => ({ ...f, fares: { ...f.fares, [key]: { ...fare, ...patch, label: pairLabel(from, to) } } }))
          const label = pairLabel(from, to)
          return (
            <li key={key} className="space-y-3 rounded-2xl border border-border p-4">
              <p className="font-medium [overflow-wrap:anywhere]">
                {label}
                {savedPairs && !savedPairs.has(key) && <span className="ml-2 rounded-full bg-teal/15 px-2 py-0.5 text-xs">Нова ділянка</span>}
              </p>
              <div className="flex flex-wrap items-center gap-3">
                <label className="flex min-h-11 items-center gap-2 text-sm">
                  <input type="checkbox" className="h-5 w-5 accent-teal-deep" checked={fare.ask} onChange={(e) => set({ ask: e.target.checked })} />
                  {PRICE_ON_REQUEST}
                </label>
                {!fare.ask && (
                  <div className="grid w-full gap-2 sm:w-auto sm:grid-cols-[9rem_7rem_11rem]">
                    <input
                      className="input"
                      inputMode="decimal"
                      placeholder="Ціна"
                      aria-label={`${label}: ціна`}
                      value={fare.amount}
                      onChange={(e) => set({ amount: e.target.value })}
                      {...invalid(errors, `fares.${key}`)}
                    />
                    <select className="input" aria-label={`${label}: валюта`} value={fare.currency} onChange={(e) => set({ currency: e.target.value })}>
                      {[...new Set([...CURRENCIES, fare.currency])].map((c) => <option key={c}>{c}</option>)}
                    </select>
                    <select className="input" aria-label={`${label}: одиниця`} value={fare.unit} onChange={(e) => set({ unit: e.target.value as TransportPriceUnit })}>
                      {Object.entries(fareUnitNames).map(([value, name]) => <option key={value} value={value}>{name}</option>)}
                    </select>
                  </div>
                )}
              </div>
              <FieldError errors={errors} field={`fares.${key}`} />
            </li>
          )
        })}
      </ul>
    </div>
  )
}
