import type {
  HomeBlock,
  HomeBlockData,
  HomeCollectionSource,
  HomeFieldError,
  HomeLink,
  HomePageContent,
  HomeSection,
} from '@gaido/api-client/api/types/home'

/** Чиста логіка редактора головної: порядок, стан блоків, злиття правок і перевірка адрес. */

export const HEADER_ID = 'header'
export const FOOTER_ID = 'footer'

/** Назви в адмінці. Набір блоків сталий, тому вони привʼязані до id. */
const BLOCK_NAMES: Record<string, string> = {
  hero: 'Банер',
  tiles: 'Плитки напрямків',
  about: 'Про проєкт',
  quote: 'Цитата',
  audience: 'Для кого платформа',
  excursions: 'Підбірка: екскурсії',
  tours: 'Підбірка: тури',
  routes: 'Підбірка: маршрути',
  specialists: 'Підбірка: спеціалісти',
  reviews: 'Останні відгуки',
  join: 'Долучайтеся: кнопки ролей',
  faq: 'Часті запитання',
  [HEADER_ID]: 'Шапка',
  [FOOTER_ID]: 'Підвал',
}

export const blockName = (id: string) => BLOCK_NAMES[id] ?? id

export const SECTION_NAMES: Record<HomeSection, string> = {
  '': 'Не повʼязано з розділом',
  guides: 'Екскурсії та тури',
  transport: 'Перевезення',
  services: 'Сервіси',
  hotels: 'Готелі',
  flights: 'Авіаквитки',
  insurance: 'Страхування',
}

/** Джерела підбірок: розділ, який їх закриває, і каталог для посилання «Усі». */
export const COLLECTION_SOURCES: Record<HomeCollectionSource, { label: string; section: HomeSection; allUrl: string }> = {
  excursions: { label: 'Екскурсії', section: 'guides', allUrl: '/svit/search' },
  tours: { label: 'Тури', section: 'guides', allUrl: '/svit/tours' },
  routes: { label: 'Маршрути перевізників', section: 'transport', allUrl: '/vezu/search' },
  specialists: { label: 'Спеціалісти', section: 'services', allUrl: '/servis/katalog?sort=new' },
}

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b)
export const sameContent = (a: HomePageContent, b: HomePageContent) => same(a, b)

/** Переносить елемент на позицію to. Позиція поза списком нічого не змінює. */
export function moveItem<T>(list: T[], from: number, to: number): T[] {
  if (from === to || !(from in list) || !(to in list)) return list
  const next = [...list]
  next.splice(to, 0, ...next.splice(from, 1))
  return next
}

/** Куди стане рядок from, якщо відпустити його на висоті y. middles — середини рядків по вертикалі. */
export function dropIndex(middles: number[], from: number, y: number): number {
  return middles.filter((middle, i) => i !== from && middle < y).length
}

/** Сервер приймає id з малих латинських літер, цифр, «_» і «-». */
export const newId = (prefix: string) => `${prefix}-${Math.random().toString(36).slice(2, 10).padEnd(8, '0')}`

/** Розділ відкритий, коли активна хоча б одна його плитка. Розділ без плитки теж відкритий. */
export function closedSections(content: HomePageContent): Set<HomeSection> {
  const tiles = content.blocks.flatMap((b) => (b.type === 'tiles' ? b.data.items : [])).filter((t) => t.section)
  const active = new Set(tiles.filter((t) => t.state === 'active').map((t) => t.section))
  return new Set(tiles.map((t) => t.section).filter((s) => !active.has(s)))
}

export type BlockState = 'visible' | 'hidden' | 'closed' | 'empty'

/** Чи побачить блок відвідувач. closed — закрито розділ, empty — у блоці не лишилося що показувати. */
export function blockState(block: HomeBlock, closed: Set<HomeSection>): BlockState {
  if (!block.visible) return 'hidden'
  switch (block.type) {
    case 'collection':
      return closed.has(block.data.section) || closed.has(COLLECTION_SOURCES[block.data.source].section) ? 'closed' : 'visible'
    case 'tiles':
      return block.data.items.some((t) => t.state !== 'hidden') ? 'visible' : 'empty'
    case 'audience':
      return block.data.items.some((i) => i.visible) ? 'visible' : 'empty'
    case 'join':
    case 'faq':
      return (block.data.items as { visible: boolean; section: HomeSection }[]).some((i) => i.visible && !closed.has(i.section)) ? 'visible' : 'empty'
    default:
      return 'visible'
  }
}

/** Що зникає з головної разом із закритим розділом. */
export function sectionDependents(content: HomePageContent, section: HomeSection): string[] {
  if (!section) return []
  const out: string[] = []
  const links = (list: HomeLink[], where: string) =>
    list.filter((l) => l.visible && l.section === section).forEach((l) => out.push(`${where} «${l.label}»`))
  for (const block of content.blocks) {
    if (!block.visible) continue
    if (block.type === 'collection' && (block.data.section === section || COLLECTION_SOURCES[block.data.source].section === section)) {
      out.push(`підбірка «${block.data.title}»`)
    }
    if (block.type === 'join') links(block.data.items, 'кнопка')
    if (block.type === 'faq') {
      block.data.items.filter((i) => i.visible && i.section === section).forEach((i) => out.push(`запитання «${i.question}»`))
    }
  }
  links(content.header.links, 'пункт шапки')
  content.footer.columns.filter((c) => c.visible).forEach((c) => links(c.links, 'посилання в підвалі'))
  links(content.footer.contacts.links, 'посилання в підвалі')
  links(content.footer.legal, 'посилання в підвалі')
  return out
}

/** Нове джерело підбірки. Адресу «Усі» змінює, лише якщо редактор не вписав власну. */
export function withSource(data: HomeBlockData['collection'], source: HomeCollectionSource): HomeBlockData['collection'] {
  const { section, allUrl } = COLLECTION_SOURCES[source]
  const ownUrl = data.all_url && data.all_url !== COLLECTION_SOURCES[data.source].allUrl
  return { ...data, source, section, all_url: ownUrl ? data.all_url : allUrl }
}

/** Абзаци в одному полі розділяє порожній рядок. */
export const joinParagraphs = (list: string[]) => list.join('\n\n')
export const splitParagraphs = (text: string) => text.split('\n\n')

/**
 * Зводить правки двох редакторів. base — версія, з якої почали обидва. Частини, які змінив лише
 * один, беруться від нього; де змінили обидва, лишається моя, а назва частини потрапляє в overlaps.
 */
export function mergeContent(base: HomePageContent, mine: HomePageContent, theirs: HomePageContent) {
  const overlaps: string[] = []
  const pick = <T,>(b: T, m: T, t: T, name: string): T => {
    if (same(m, b)) return t
    if (!same(t, b) && !same(m, t) && !overlaps.includes(name)) overlaps.push(name)
    return m
  }
  const ids = (c: HomePageContent) => c.blocks.map((b) => b.id)
  const find = (c: HomePageContent, id: string) => c.blocks.find((b) => b.id === id)
  const blocks = pick(ids(base), ids(mine), ids(theirs), 'Порядок блоків').flatMap((id) => {
    const [b, m, t] = [find(base, id), find(mine, id), find(theirs, id)]
    if (!b || !m || !t) return m ?? t ?? []
    const name = blockName(id)
    return [{ ...m, visible: pick(b.visible, m.visible, t.visible, name), data: pick(b.data, m.data, t.data, name) } as HomeBlock]
  })
  const content: HomePageContent = {
    blocks,
    header: pick(base.header, mine.header, theirs.header, blockName(HEADER_ID)),
    footer: pick(base.footer, mine.footer, theirs.footer, blockName(FOOTER_ID)),
  }
  return { content, overlaps }
}

/** Ті самі правила, що й на сервері: помилку видно одразу, не чекаючи на збереження. */
export function linkProblem(raw: string): string {
  const url = raw.trim()
  if (!url) return ''
  const message = 'Вкажіть адресу на сайті, що починається з «/», або повну адресу з https://'
  if (url.length > 500 || /[\s\\]/.test(url)) return message
  if (/^#./.test(url)) return ''
  if (url.startsWith('/')) {
    const path = url.split(/[?#]/)[0]
    return url.startsWith('//') || path.split('/').includes('..') || /^\/api(\/|$)/.test(path) ? message : ''
  }
  if (/^mailto:[^@]+@[^@]+$/i.test(url) || /^tel:./i.test(url)) return ''
  if (!/^https:\/\//i.test(url)) return message
  try {
    const parsed = new URL(url)
    return parsed.hostname && !parsed.username ? '' : message
  } catch {
    return message
  }
}

export const errorKey = (e: Pick<HomeFieldError, 'block_id' | 'item_id' | 'field'>) => `${e.block_id}|${e.item_id ?? ''}|${e.field}`

type Named = { id: string; title?: string; label?: string; question?: string }

function itemsOf(content: HomePageContent, blockId: string): Named[] {
  if (blockId === HEADER_ID) return content.header.links
  if (blockId === FOOTER_ID) {
    const { columns, contacts, legal } = content.footer
    return [...columns, ...columns.flatMap((c) => c.links), ...contacts.links, ...legal]
  }
  const block = content.blocks.find((b) => b.id === blockId)
  return block && 'items' in block.data ? block.data.items : []
}

/** Елемент помилки вже видалили: показувати її ніде. */
export const isStaleError = (content: HomePageContent, error: HomeFieldError) =>
  Boolean(error.item_id) && error.code !== 'bad_id' && !itemsOf(content, error.block_id).some((i) => i.id === error.item_id)

/** Де помилка: «Плитки напрямків → Екскурсії та тури». */
export function errorPlace(content: HomePageContent, error: HomeFieldError): string {
  const item = error.item_id ? itemsOf(content, error.block_id).find((i) => i.id === error.item_id) : undefined
  const name = item && (item.title || item.label || item.question || 'елемент без назви')
  return [blockName(error.block_id), name].filter(Boolean).join(' → ')
}
