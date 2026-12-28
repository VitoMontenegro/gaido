import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { adminApi } from '@gaido/api-client/api/client'
import type { AdminCarrierDocument } from '@gaido/api-client/api/admin'
import { carrierDocumentNames, formatCarrierDocument } from '@gaido/api-client/carrierDocuments'

/** Документи перевізника; файл отримуємо запитом із токеном, прямого посилання немає. */
export function AdminCarrierDocuments({ providerId }: { providerId: number }) {
  const [open, setOpen] = useState(false)
  const { data, isLoading, error } = useQuery({
    queryKey: ['admin-carrier-documents', providerId],
    queryFn: () => adminApi.carrierDocuments(providerId),
    enabled: open,
    staleTime: 0,
  })

  const load = async (doc: AdminCarrierDocument, download: boolean) => {
    if (!doc.id) return
    // Вкладку відкриваємо одразу: після await браузер вважав би її спливним вікном.
    const tab = download ? null : window.open('', '_blank')
    if (tab) tab.opener = null
    try {
      const { blob } = await adminApi.fetchCarrierDocument(doc.id)
      const url = URL.createObjectURL(blob)
      if (tab) {
        tab.location.href = url
      } else {
        const a = document.createElement('a')
        a.href = url
        a.download = `${doc.type}-${providerId}.${blob.type.split('/')[1]?.replace('jpeg', 'jpg') ?? 'bin'}`
        a.click()
      }
      window.setTimeout(() => URL.revokeObjectURL(url), 60_000)
    } catch (e) {
      tab?.close()
      window.alert(e instanceof Error ? e.message : 'Не вдалося відкрити документ')
    }
  }

  return (
    <div className="mt-2 text-sm">
      <button type="button" className="text-teal hover:underline" aria-expanded={open} onClick={() => setOpen(!open)}>
        Документи для значка
      </button>
      {open && (
        <div className="mt-2 space-y-2 rounded-xl border border-divider p-3">
          {isLoading && <p className="text-stone-500">Завантаження…</p>}
          {error && <p className="text-red-600">{error.message}</p>}
          {data && (
            <>
              <p className="text-stone-500">{data.complete ? 'Комплект повний, значок показується.' : 'Комплект неповний, значка немає.'}</p>
              <ul className="space-y-2">
                {data.items.map((doc) => (
                  <li key={doc.type} className="flex flex-wrap items-center gap-x-3 gap-y-1">
                    <span>{carrierDocumentNames[doc.type]}{!doc.required && ' (не для поточного статусу)'}</span>
                    {doc.uploaded ? (
                      <>
                        <span className="text-stone-500">{formatCarrierDocument(doc)}</span>
                        <button type="button" className="text-teal hover:underline" onClick={() => void load(doc, false)}>Відкрити</button>
                        <button type="button" className="text-teal hover:underline" onClick={() => void load(doc, true)}>Завантажити</button>
                      </>
                    ) : (
                      <span className="text-stone-500">не завантажено</span>
                    )}
                  </li>
                ))}
              </ul>
            </>
          )}
        </div>
      )}
    </div>
  )
}
