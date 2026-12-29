import { useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { carrierApi } from '@gaido/api-client/api/carrier'
import { formatApiError } from '@gaido/api-client/api/http'
import type { CarrierDocument, CarrierDocuments } from '@gaido/api-client/api/types/carrier'
import { carrierDocumentNames, formatCarrierDocument } from '@gaido/api-client/carrierDocuments'
import { pageTitle } from '@gaido/site-urls/brand'
import CarrierBadge from '../../components/CarrierBadge'
import { carrierTypeNames } from '../../lib/carrierLabels'
import { Seo } from '../../lib/seo'

const queryKey = ['carrier-documents']

function DocumentField({ doc, maxBytes }: { doc: CarrierDocument; maxBytes: number }) {
  const qc = useQueryClient()
  const input = useRef<HTMLInputElement>(null)
  const [error, setError] = useState('')
  const [confirming, setConfirming] = useState(false)
  const name = carrierDocumentNames[doc.type]
  const done = (next: CarrierDocuments) => {
    setConfirming(false)
    qc.setQueryData(queryKey, next)
    // Значок показують і меню кабінету, і картки рейсів.
    void qc.invalidateQueries({ queryKey: ['carrier-account'] })
  }
  const options = { onMutate: () => setError(''), onSuccess: done, onError: (e: unknown) => setError(formatApiError(e)) }
  const upload = useMutation({ mutationFn: (file: File) => carrierApi.uploadDocument(doc.type, file), ...options })
  const remove = useMutation({ mutationFn: () => carrierApi.deleteDocument(doc.type), ...options })
  const busy = upload.isPending || remove.isPending

  const pick = (file?: File) => {
    if (input.current) input.current.value = ''
    if (!file) return
    if (file.size > maxBytes) {
      setError(`Файл завеликий. Дозволено до ${Math.floor(maxBytes / 1024 / 1024)} МБ`)
      return
    }
    upload.mutate(file)
  }

  return (
    <li className="card space-y-2 p-5">
      <h3 className="font-medium [overflow-wrap:anywhere]">{name}</h3>
      <p className="text-sm text-muted" role="status">
        {upload.isPending ? 'Завантажуємо…' : remove.isPending ? 'Видаляємо…' : doc.uploaded ? `✓ Завантажено · ${formatCarrierDocument(doc)}` : 'Не завантажено'}
      </p>
      {error && <p className="text-sm text-red-600" role="alert">{error}</p>}
      <input
        ref={input}
        type="file"
        className="hidden"
        aria-label={name}
        accept="application/pdf,image/jpeg,image/png,image/webp"
        onChange={(e) => pick(e.target.files?.[0])}
      />
      {confirming ? (
        <div className="space-y-2 rounded-lg bg-sand-100 p-3 text-sm">
          <p>Видалити файл? Відновити його не можна.{doc.required && ' Без нього значок не показується.'}</p>
          <div className="flex flex-wrap gap-2">
            <button type="button" className="btn-primary btn-danger min-h-11" disabled={busy} onClick={() => remove.mutate()}>Видалити</button>
            <button type="button" className="btn-secondary min-h-11" disabled={busy} onClick={() => setConfirming(false)}>Скасувати</button>
          </div>
        </div>
      ) : (
        <div className="flex flex-wrap items-center gap-4">
          {doc.required && (
            <button type="button" className="btn-secondary min-h-11" disabled={busy} aria-label={`${doc.uploaded ? 'Замінити' : 'Завантажити'}: ${name}`} onClick={() => input.current?.click()}>
              {doc.uploaded ? 'Замінити' : 'Завантажити'}
            </button>
          )}
          {doc.uploaded && (
            <button type="button" className="min-h-11 text-sm text-red-700 hover:underline" disabled={busy} aria-label={`Видалити: ${name}`} onClick={() => setConfirming(true)}>
              Видалити
            </button>
          )}
        </div>
      )}
    </li>
  )
}

export default function DocumentsAccountPage() {
  const account = useQuery({ queryKey: ['carrier-account'], queryFn: () => carrierApi.account() })
  const hasProfile = Boolean(account.data?.profile)
  const { data, isLoading, isError, error } = useQuery({ queryKey, queryFn: () => carrierApi.documents(), enabled: hasProfile })
  const failure = account.error ?? (isError ? error : null)
  const required = data?.items.filter((d) => d.required) ?? []
  const other = data?.items.filter((d) => !d.required) ?? []

  return (
    <div className="mx-auto max-w-2xl space-y-6">
      <Seo title={pageTitle('Документи')} path="/account/documents" noIndex />
      <h1 className="section-title-sm">Документи</h1>
      <div className="space-y-2 rounded-xl bg-teal/10 p-4 text-sm text-ink">
        <p>Завантажені документи бачить лише адміністрація сайту.</p>
        <p>Якщо для бронювання потрібна передоплата, рекомендуємо завантажити документи.</p>
      </div>
      {failure ? (
        <p className="text-sm text-red-600" role="alert">{formatApiError(failure)}</p>
      ) : account.isLoading || isLoading ? (
        <p className="text-muted">Завантаження…</p>
      ) : !hasProfile ? (
        <p className="card p-5 text-muted">
          Спочатку збережіть <Link to="/account/carrier" className="text-brand-700 hover:underline">профіль перевізника</Link>.
        </p>
      ) : data && (
        <>
          <section className="space-y-3">
            <div className="text-sm text-muted">
              <p>
                Ваш статус: <strong className="text-ink">{carrierTypeNames[data.carrier_type]}</strong>.{' '}
                <Link to="/account/carrier" className="text-brand-700 hover:underline">Змінити в профілі</Link>
              </p>
              <p>PDF, JPG, PNG або WebP до {Math.floor(data.max_bytes / 1024 / 1024)} МБ. Кілька сторінок додайте одним PDF.</p>
            </div>
            {data.complete ? (
              <CarrierBadge show />
            ) : (
              <p className="text-sm">Завантажте всі документи зі списку, щоб отримати значок «Перевірений перевізник». Це добровільно: публікувати рейси й приймати бронювання можна й без них.</p>
            )}
            <ul className="space-y-3">
              {required.map((d) => <DocumentField key={d.type} doc={d} maxBytes={data.max_bytes} />)}
            </ul>
          </section>
          {other.length > 0 && (
            <section className="space-y-3">
              <div>
                <h2 className="font-medium">Інші документи</h2>
                <p className="text-sm text-muted">Для вашого поточного статусу вони не потрібні. Їх можна видалити.</p>
              </div>
              <ul className="space-y-3">
                {other.map((d) => <DocumentField key={d.type} doc={d} maxBytes={data.max_bytes} />)}
              </ul>
            </section>
          )}
        </>
      )}
    </div>
  )
}
