import type { SearchState } from '../../lib/searchParams'

type Props = {
  value: SearchState
  carriers: Array<{ provider_id: number; name: string }>
  onChange: (patch: Partial<SearchState>) => void
}

const FIELD = 'input vezu-focus min-h-11 min-w-0 py-2'
const LABEL = 'min-w-0 space-y-1 text-sm font-medium text-ink'

/** Сортування та фільтри; кожна зміна одразу потрапляє в адресу. */
export default function SearchFilters({ value, carriers, onChange }: Props) {
  return (
    <div className="grid grid-cols-2 gap-3 md:grid-cols-3 lg:flex lg:flex-wrap lg:justify-end">
      <label className={`${LABEL} lg:w-52`}>
        <span className="block">Сортування</span>
        <select className={FIELD} value={value.sort} onChange={(e) => onChange({ sort: e.target.value as SearchState['sort'] })}>
          <option value="departure">За часом виїзду</option>
          <option value="duration">За тривалістю</option>
          <option value="price">За ціною</option>
        </select>
      </label>
      <label className={`${LABEL} lg:w-44`}>
        <span className="block">Пересадки</span>
        <select className={FIELD} value={value.transfers} onChange={(e) => onChange({ transfers: e.target.value as SearchState['transfers'] })}>
          <option value="">Усі рейси</option>
          <option value="direct">Прямі</option>
          <option value="transfer">З пересадкою</option>
        </select>
      </label>
      <label className={`${LABEL} col-span-2 md:col-span-1 lg:w-52`}>
        <span className="block">Перевізник</span>
        <select className={FIELD} value={value.provider ?? ''} onChange={(e) => onChange({ provider: Number(e.target.value) || undefined })}>
          <option value="">Усі перевізники</option>
          {carriers.map((c) => (
            <option key={c.provider_id} value={c.provider_id}>
              {c.name || 'Перевізник'}
            </option>
          ))}
          {value.provider && !carriers.some((c) => c.provider_id === value.provider) && (
            <option value={value.provider}>Обраний перевізник</option>
          )}
        </select>
      </label>
      <label className={`${LABEL} lg:w-36`}>
        <span className="block">Виїзд з</span>
        <input type="time" className={FIELD} value={value.departFrom} onChange={(e) => onChange({ departFrom: e.target.value })} />
      </label>
      <label className={`${LABEL} lg:w-36`}>
        <span className="block">Виїзд до</span>
        <input type="time" className={FIELD} value={value.departTo} onChange={(e) => onChange({ departTo: e.target.value })} />
      </label>
    </div>
  )
}
