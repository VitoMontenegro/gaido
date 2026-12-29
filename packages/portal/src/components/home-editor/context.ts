import { createContext, useContext } from 'react'
import type { HomeFieldError, HomePageContent } from '@gaido/api-client/api/types/home'
import { errorKey } from '../../lib/homeEditor'

type Editor = {
  content: HomePageContent
  errors: HomeFieldError[]
  /** Поле змінили: помилка про нього вже застаріла. */
  clearError: (key: string) => void
  /** Повідомлення для екранного диктора. */
  announce: (message: string) => void
  /** Розгорнуті картки елементів: «блок/елемент». */
  openItems: ReadonlySet<string>
  setItemOpen: (key: string, open: boolean) => void
}

export const EditorContext = createContext<Editor | null>(null)
/** Блок і елемент, яким належать поля всередині. */
export const ScopeContext = createContext<{ blockId: string; itemId: string }>({ blockId: '', itemId: '' })

export function useEditor(): Editor {
  const editor = useContext(EditorContext)
  if (!editor) throw new Error('useEditor поза редактором головної')
  return editor
}

export const fieldId = (blockId: string, itemId: string, field: string) => `home-${blockId}-${itemId}-${field}`.replace(/[^\w-]/g, '_')

/** id поля для підпису та помилка сервера про нього. */
export function useField(field: string) {
  const { errors, clearError } = useEditor()
  const { blockId, itemId } = useContext(ScopeContext)
  const key = errorKey({ block_id: blockId, item_id: itemId, field })
  const error = errors.find((e) => errorKey(e) === key)?.message ?? ''
  return { id: fieldId(blockId, itemId, field), error, touch: () => error && clearError(key) }
}
