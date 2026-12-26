type Props = {
  loading: boolean
  error?: string
  onClick: () => void
  className?: string
}

/** Кнопка, що відкриває контакти окремим запитом. */
export default function RevealContactsButton({ loading, error, onClick, className = 'btn-primary w-full' }: Props) {
  return (
    <div className="space-y-2">
      <button type="button" className={className} disabled={loading} onClick={onClick}>
        {loading ? 'Завантаження…' : 'Показати контакти'}
      </button>
      {error && (
        <p className="text-sm text-red-700" role="alert">
          {error}
        </p>
      )}
    </div>
  )
}
