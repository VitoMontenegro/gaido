export type SuggestOption = {
  /** Унікальний ключ у межах списку. */
  key: string
  label: string
  /** Пояснення поруч із назвою: країна міста, тип запису. */
  hint?: string
  /** Додаткові слова для пошуку, наприклад slug латиницею. */
  keywords?: string
}

/** Нижній регістр, один вигляд апострофа, без зайвих пробілів. */
export function normalizeSuggest(text: string): string {
  return text.toLocaleLowerCase('uk-UA').replace(/['’`]/g, 'ʼ').replace(/\s+/g, ' ').trim()
}

/** Спершу збіг із початком назви, далі з початком будь-якого слова, далі решта. */
export function matchOptions<T extends SuggestOption>(options: readonly T[], text: string, limit = 8): T[] {
  const q = normalizeSuggest(text)
  if (!q) return []
  const ranked: T[][] = [[], [], []]
  for (const option of options) {
    const label = normalizeSuggest(option.label)
    if (label.startsWith(q)) ranked[0].push(option)
    else if (label.includes(` ${q}`) || option.keywords?.startsWith(q)) ranked[1].push(option)
    else if (label.includes(q)) ranked[2].push(option)
  }
  return ranked.flat().slice(0, limit)
}

/** Єдиний запис, який людина мала на увазі; null — назва не знайдена або неоднозначна. */
export function resolveOption<T extends SuggestOption>(options: readonly T[], text: string): T | null {
  const q = normalizeSuggest(text)
  const exact = options.filter((option) => normalizeSuggest(option.label) === q)
  const found = exact.length ? exact : matchOptions(options, text, 2)
  return found.length === 1 ? found[0] : null
}
