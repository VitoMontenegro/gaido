import { useContext, useEffect, useRef, type ReactNode } from 'react'
import { cn } from '@gaido/ui-primitives/cn'
import { moveItem, newId } from '../../lib/homeEditor'
import { fieldId, ScopeContext, useEditor, useField } from './context'
import SortableList from './SortableList'

type Item = { id: string; visible?: boolean }

type Props<T extends Item> = {
  /** Поле списку на сервері: до нього привʼязана помилка про весь список. */
  field: string
  label: string
  items: T[]
  onChange: (items: T[]) => void
  create: (id: string) => T
  idPrefix: string
  addLabel: string
  name: (item: T) => string
  /** Мітка стану, коли він складніший за «показано / приховано». */
  badge?: (item: T) => ReactNode
  /** Додаткове пояснення перед видаленням. */
  deleteNote?: string
  /** id вкладених елементів: помилка в них показується і на картці. */
  nested?: (item: T) => string[]
  children: (item: T, update: (patch: Partial<T>) => void) => ReactNode
}

const MAX_ITEMS = 50

/** Картки елементів блока: додати, змінити, приховати, видалити, переставити. */
export default function ItemList<T extends Item>({ field, label, items, onChange, create, idPrefix, addLabel, name, badge, deleteNote, nested, children }: Props<T>) {
  const { errors, announce, openItems, setItemOpen } = useEditor()
  const { blockId } = useContext(ScopeContext)
  const { error } = useField(field)
  const addRef = useRef<HTMLButtonElement>(null)
  const added = useRef('')
  const title = (item: T) => name(item) || 'Без назви'
  const openKey = (id: string) => `${blockId}/${id}`

  // Новий елемент уже в списку: фокус переходить на його картку.
  useEffect(() => {
    if (!added.current) return
    document.getElementById(fieldId(blockId, added.current, 'card'))?.focus()
    added.current = ''
  }, [items, blockId])

  const add = () => {
    const item = create(newId(idPrefix))
    onChange([...items, item])
    setItemOpen(openKey(item.id), true)
    announce(`Додано елемент, позиція ${items.length + 1}`)
    added.current = item.id
  }

  const remove = (item: T) => {
    if (!window.confirm([`Видалити «${title(item)}»?`, deleteNote].filter(Boolean).join('\n\n'))) return
    onChange(items.filter((i) => i.id !== item.id))
    announce(`«${title(item)}» видалено`)
    addRef.current?.focus()
  }

  return (
    <section className="space-y-3" aria-label={label}>
      <h4 className="font-medium text-ink">{label}</h4>
      {error && <p className="text-sm text-red-700">{error}</p>}
      {items.length === 0 && <p className="text-sm text-muted">Поки порожньо.</p>}
      <SortableList items={items} name={title} label={label} rowClassName="card-flat p-3" onMove={(from, to) => onChange(moveItem(items, from, to))}>
        {(item, { handle, arrows }) => {
          const open = openItems.has(openKey(item.id))
          const ids = [item.id, ...(nested?.(item) ?? [])]
          const problems = errors.filter((e) => e.block_id === blockId && e.item_id && ids.includes(e.item_id)).length
          const update = (patch: Partial<T>) => onChange(items.map((i) => (i.id === item.id ? { ...i, ...patch } : i)))
          return (
            <>
              <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
                <div className="flex min-w-0 flex-[1_1_14rem] items-center gap-1">
                  {handle}
                  <button
                    type="button"
                    id={fieldId(blockId, item.id, 'card')}
                    className="flex min-h-10 min-w-0 flex-1 items-center gap-2 rounded-lg px-1 text-left hover:bg-tint focus-visible:outline-2 focus-visible:outline-teal-deep"
                    aria-expanded={open}
                    onClick={() => setItemOpen(openKey(item.id), !open)}
                  >
                    <span className={cn('min-w-0 [overflow-wrap:anywhere]', item.visible === false && 'text-muted')}>{title(item)}</span>
                    <span className={cn('ml-auto text-teal-deep transition-transform motion-reduce:transition-none', open && 'rotate-180')} aria-hidden>⌄</span>
                  </button>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  {problems > 0 && <span className="text-sm font-medium text-red-700">Помилок: {problems}</span>}
                  {badge?.(item)}
                  {item.visible !== undefined && (
                    <button
                      type="button"
                      className="btn-secondary text-sm"
                      onClick={() => {
                        update({ visible: !item.visible } as Partial<T>)
                        announce(`«${title(item)}» ${item.visible ? 'приховано' : 'показано'}`)
                      }}
                    >
                      {item.visible ? 'Приховати' : 'Показати'}
                      <span className="sr-only">: {title(item)}</span>
                    </button>
                  )}
                  {arrows}
                  <button type="button" className="btn-ghost btn-danger text-sm" onClick={() => remove(item)}>
                    Видалити<span className="sr-only">: {title(item)}</span>
                  </button>
                </div>
              </div>
              {open && (
                <ScopeContext.Provider value={{ blockId, itemId: item.id }}>
                  <div className="mt-3 space-y-4 border-t border-divider pt-3">{children(item, update)}</div>
                </ScopeContext.Provider>
              )}
            </>
          )
        }}
      </SortableList>
      <button ref={addRef} type="button" className="btn-secondary text-sm" disabled={items.length >= MAX_ITEMS} onClick={add}>
        + {addLabel}
      </button>
    </section>
  )
}
