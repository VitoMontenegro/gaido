import { useState } from 'react'
import HomeEditor from './home-editor/HomeEditor'
import { PlacePagesEditor } from './PlacePagesEditor'

const PAGES = [
  { id: 'home', label: 'Головна' },
  { id: 'svit', label: 'Світ' },
  { id: 'servis', label: 'Сервіси' },
  { id: 'places', label: 'Країни та міста' },
] as const

/** Вкладка «Сторінки»: головна порталу та сторінки країн і міст. */
export default function AdminSitePages() {
  const [page, setPage] = useState<(typeof PAGES)[number]['id']>('home')
  return (
    <div className="space-y-5">
      <nav className="flex flex-wrap gap-2" aria-label="Сторінки">
        {PAGES.map((p) => (
          <button
            key={p.id}
            type="button"
            aria-current={p.id === page ? 'page' : undefined}
            data-leaves-page={p.id === page ? undefined : ''}
            className={p.id === page ? 'btn-primary' : 'btn-secondary'}
            onClick={() => setPage(p.id)}
          >
            {p.label}
          </button>
        ))}
      </nav>
      {page === 'places' ? <PlacePagesEditor /> : <HomeEditor key={page} page={page} />}
    </div>
  )
}
