import { useEffect } from 'react'

const MESSAGE = 'Зміни на сторінці не збережено. Піти зі сторінки?\n\nВони лишаться в цій вкладці браузера: щоб повернутися до них, знову відкрийте відповідний розділ у «Сторінках».'

/** Кнопки, що закривають редактор без зміни адреси, позначають атрибутом data-leaves-page. */
const LEAVES = 'a[href]:not([target="_blank"]), [data-leaves-page]'

/** Перепитує, перш ніж закрити редактор із незбереженими змінами. */
export function useUnsavedGuard(dirty: boolean) {
  useEffect(() => {
    if (!dirty) return
    const onUnload = (e: BeforeUnloadEvent) => e.preventDefault()
    // Фаза перехоплення: рішення ухвалюється раніше, ніж клік побачать роутер і React.
    const onClick = (e: MouseEvent) => {
      if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || !(e.target instanceof Element)) return
      if (!e.target.closest(LEAVES) || window.confirm(MESSAGE)) return
      e.preventDefault()
      e.stopPropagation()
    }
    window.addEventListener('beforeunload', onUnload)
    document.addEventListener('click', onClick, true)
    return () => {
      window.removeEventListener('beforeunload', onUnload)
      document.removeEventListener('click', onClick, true)
    }
  }, [dirty])
}
