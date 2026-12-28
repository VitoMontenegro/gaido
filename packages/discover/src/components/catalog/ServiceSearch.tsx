import { useEffect, useId, useMemo, useRef, useState, type ReactNode } from 'react'
import { MagnifyingGlassIcon, MapPinIcon } from '@heroicons/react/24/outline'
import type { City } from '@gaido/api-client/api/types/catalog'
import SuggestField from '@gaido/ui-primitives/SuggestField'
import { cn } from '@gaido/ui-primitives/cn'
import { resolveOption, type SuggestOption } from '@gaido/ui-primitives/suggest'
import { findPlace, useCategories, useCategoryGroups, usePlaceOptions, type PlaceOption } from '../../hooks/useCatalogOptions'
import { SEARCH_MAX_LENGTH } from '../../lib/catalogUrl'

export type ServiceSearchValue = {
  q: string
  /** Категорія або група, обрана з підказок замість тексту. */
  category?: string
  city: string
  country: string
  /** Місто, обране саме зараз. */
  picked?: City
}

type CategoryOption = SuggestOption & { slug: string }

type Props = {
  q?: string
  city?: string
  country?: string
  onSearch: (value: ServiceSearchValue) => void
  /** Додаткові кнопки поруч зі «Знайти». */
  actions?: ReactNode
  className?: string
}

/** Пошук головної та каталогу: що шукаємо й необовʼязкове місце одним полем. */
export default function ServiceSearch({ q = '', city = '', country = '', onSearch, actions, className }: Props) {
  const id = useId()
  const placeRef = useRef<HTMLInputElement>(null)
  // null — поле не чіпали, показуємо значення з адреси.
  const [text, setText] = useState<string | null>(null)
  const [category, setCategory] = useState<CategoryOption | null>(null)
  const [placeText, setPlaceText] = useState<string | null>(null)
  const [place, setPlace] = useState<PlaceOption | null>(null)
  const [placeError, setPlaceError] = useState('')

  const categories = useCategories()
  const groups = useCategoryGroups()
  const places = usePlaceOptions()

  useEffect(() => {
    setText(null)
    setCategory(null)
  }, [q])
  useEffect(() => {
    setPlaceText(null)
    setPlace(null)
    setPlaceError('')
  }, [city, country])

  const groupOptions = useMemo<CategoryOption[]>(
    () => (groups.data?.items ?? []).map((g) => ({ key: g.path, slug: g.path.slice(1), label: g.name, hint: 'категорія' })),
    [groups.data],
  )
  const categoryOptions = useMemo<CategoryOption[]>(() => {
    const known = new Set(groupOptions.map((o) => o.slug))
    const rest = (categories.data?.items ?? []).filter((c) => !known.has(c.slug))
    return [...groupOptions, ...rest.map((c) => ({ key: `/${c.slug}`, slug: c.slug, label: c.name, hint: 'категорія' }))]
  }, [categories.data, groupOptions])

  const submit = () => {
    const what = category ? { q: '', category: category.slug } : { q: (text ?? q).trim() }
    if (placeText === null) return done({ ...what, city, country })
    if (!placeText.trim()) return done({ ...what, city: '', country: '' })

    const option = place ?? resolveOption(places.options, placeText)
    if (!option) {
      setPlaceError(
        places.failed
          ? 'Не вдалося завантажити міста й країни. Спробуйте ще раз або очистьте поле.'
          : places.loading
            ? 'Список міст і країн ще завантажується. Спробуйте за мить.'
            : 'Оберіть місто або країну зі списку чи очистьте поле.',
      )
      if (places.failed) places.retry()
      placeRef.current?.focus()
      return
    }
    done({ ...what, city: option.city?.slug ?? '', country: option.country, picked: option.city ?? undefined })
  }

  const done = (value: ServiceSearchValue) => {
    setText(null)
    setCategory(null)
    setPlaceText(null)
    setPlace(null)
    setPlaceError('')
    onSearch(value)
  }

  return (
    <form
      role="search"
      className={cn('servis-search', className)}
      onSubmit={(e) => {
        e.preventDefault()
        submit()
      }}
    >
      <SuggestField
        id={`${id}-q`}
        className="servis-search__what"
        label="Що шукаєте?"
        placeholder="Що шукаєте?"
        icon={<MagnifyingGlassIcon className="h-5 w-5" />}
        maxLength={SEARCH_MAX_LENGTH}
        value={text ?? q}
        options={categoryOptions}
        defaults={groupOptions}
        onChange={(value) => {
          setText(value)
          setCategory(null)
        }}
        onPick={(option) => {
          setText(option.label)
          setCategory(option)
        }}
      />
      <SuggestField
        id={`${id}-place`}
        className="servis-search__where"
        inputRef={placeRef}
        label="Місто або країна"
        placeholder="Місто або країна"
        icon={<MapPinIcon className="h-5 w-5" />}
        value={placeText ?? findPlace(places.options, city, country)?.label ?? ''}
        options={places.options}
        defaults={places.popular}
        emptyText={places.loading ? 'Завантажуємо…' : places.failed ? 'Не вдалося завантажити список' : 'Нічого не знайдено'}
        error={placeError}
        onOpen={() => {
          if (places.failed) places.retry()
        }}
        onChange={(value) => {
          setPlaceText(value)
          setPlace(null)
          setPlaceError('')
        }}
        onPick={(option) => {
          setPlaceText(option.label)
          setPlace(option)
          setPlaceError('')
        }}
      />
      <div className="servis-search__actions">
        <button type="submit" className="vezu-btn vezu-btn--primary servis-search__btn">Знайти</button>
        {actions}
      </div>
    </form>
  )
}
