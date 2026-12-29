import { describe, expect, it } from 'vitest'
import type { HomeBlock, HomePageContent, HomeTile, HomeTileState } from '@gaido/api-client/api/types/home'
import { blockState, closedSections, dropIndex, errorPlace, isStaleError, joinParagraphs, linkProblem, mergeContent, moveItem, newId, sectionDependents, splitParagraphs, withSource } from './homeEditor'

const photo = { url: '', focus_x: 50, focus_y: 50 }
const tile = (id: string, section: HomeTile['section'], state: HomeTileState): HomeTile => ({
  id, section, state, title: `Плитка ${id}`, text: '', icon: '', badge: '', button_label: '', url: '', image: { desktop: photo, mobile: photo, alt: '' },
})
const link = (id: string, section: HomeTile['section'], label: string) => ({ id, visible: true, section, label, url: '/' })

function content(...states: HomeTileState[]): HomePageContent {
  return {
    blocks: [
      { id: 'quote', type: 'quote', visible: true, data: { background: 'mint', text: 'цитата' } },
      { id: 'tiles', type: 'tiles', visible: true, data: { background: 'mint', items: states.map((s, i) => tile(`t${i}`, 'transport', s)) } },
      { id: 'routes', type: 'collection', visible: true, data: { background: 'page', title: 'Нові маршрути', source: 'routes', section: 'transport', country: '', limit: 3, all_label: 'Усі', all_url: '/vezu/search', card_label: '' } },
      { id: 'join', type: 'join', visible: true, data: { background: 'mint', title: '', text: '', items: [link('carrier', 'transport', 'Я перевізник')] } },
    ],
    header: { links: [link('vezu', 'transport', 'Перевезення'), link('home', '', 'Головна')] },
    footer: { tagline: '', columns: [], contacts: { title: '', email: '', links: [] }, legal: [], copyright: '', top_label: '' },
  }
}
const edit = (c: HomePageContent, id: string, patch: (b: HomeBlock) => unknown) =>
  ({ ...c, blocks: c.blocks.map((b) => (b.id === id ? patch(b) : b)) }) as HomePageContent
const quote = (c: HomePageContent, text: string) => edit(c, 'quote', (b) => ({ ...b, data: { ...b.data, text } }))
const find = (c: HomePageContent, id: string) => c.blocks.find((b) => b.id === id)!

describe('порядок', () => {
  it('переносить елемент і не змінює вихідний список', () => {
    const list = ['a', 'b', 'c', 'd']
    expect(moveItem(list, 0, 2)).toEqual(['b', 'c', 'a', 'd'])
    expect(moveItem(list, 3, 0)).toEqual(['d', 'a', 'b', 'c'])
    expect(list).toEqual(['a', 'b', 'c', 'd'])
  })

  it('за межами списку нічого не робить', () => {
    const list = ['a', 'b']
    expect(moveItem(list, 0, -1)).toBe(list)
    expect(moveItem(list, 1, 2)).toBe(list)
    expect(moveItem(list, 5, 0)).toBe(list)
  })

  it('місце під час перетягування рахує без самого рядка', () => {
    const middles = [10, 30, 50, 70]
    expect(dropIndex(middles, 0, 5)).toBe(0)
    expect(dropIndex(middles, 0, 55)).toBe(2)
    expect(dropIndex(middles, 3, 20)).toBe(1)
    expect(dropIndex(middles, 1, 500)).toBe(3)
  })

  it('id нового елемента приймає сервер', () => {
    expect(newId('link')).toMatch(/^[a-z0-9][a-z0-9_-]{0,63}$/)
    expect(newId('link')).not.toBe(newId('link'))
  })
})

describe('закритий розділ', () => {
  it('ховає підбірку й кнопку, поки немає активної плитки', () => {
    const closed = closedSections(content('soon', 'hidden'))
    expect([...closed]).toEqual(['transport'])
    expect(blockState(find(content('soon'), 'routes'), closed)).toBe('closed')
    expect(blockState(find(content('soon'), 'join'), closed)).toBe('empty')
    expect(closedSections(content('soon', 'active')).size).toBe(0)
    expect(closedSections(content()).size).toBe(0)
  })

  it('порожні плитки та прихований блок', () => {
    expect(blockState(find(content('hidden'), 'tiles'), new Set())).toBe('empty')
    expect(blockState({ ...find(content(), 'quote'), visible: false } as HomeBlock, new Set())).toBe('hidden')
  })

  it('перелічує, що зникне', () => {
    expect(sectionDependents(content('active'), 'transport')).toEqual(['підбірка «Нові маршрути»', 'кнопка «Я перевізник»', 'пункт шапки «Перевезення»'])
    expect(sectionDependents(content('active'), '')).toEqual([])
  })
})

describe('злиття правок двох редакторів', () => {
  const base = content('active')

  it('бере зміни обох, якщо вони в різних блоках', () => {
    const mine = quote(base, 'моя')
    const theirs = edit({ ...base, blocks: moveItem(base.blocks, 0, 2) }, 'join', (b) => ({ ...b, visible: false }))
    const { content: merged, overlaps } = mergeContent(base, mine, theirs)
    expect(overlaps).toEqual([])
    expect(merged.blocks.map((b) => b.id)).toEqual(['tiles', 'routes', 'quote', 'join'])
    expect(find(merged, 'quote').data).toMatchObject({ text: 'моя' })
    expect(find(merged, 'join').visible).toBe(false)
  })

  it('видимість і вміст одного блока не заважають одне одному', () => {
    const { content: merged, overlaps } = mergeContent(base, quote(base, 'моя'), edit(base, 'quote', (b) => ({ ...b, visible: false })))
    expect(overlaps).toEqual([])
    expect(find(merged, 'quote')).toMatchObject({ visible: false, data: { text: 'моя' } })
  })

  it('де змінили обидва, лишає моє й називає блок', () => {
    const { content: merged, overlaps } = mergeContent(base, quote(base, 'моя'), quote(base, 'чужа'))
    expect(overlaps).toEqual(['Цитата'])
    expect(find(merged, 'quote').data).toMatchObject({ text: 'моя' })
    expect(mergeContent(base, quote(base, 'та сама'), quote(base, 'та сама')).overlaps).toEqual([])
  })
})

describe('поля форм', () => {
  it('адреси: ті самі правила, що й на сервері', () => {
    for (const ok of ['', '/svit/', '/servis/katalog?sort=new', '#about', '/#about', 'https://t.me/gaido', 'mailto:a@b.ua', 'tel:+380441112233']) {
      expect(linkProblem(ok), ok).toBe('')
    }
    for (const bad of ['svit', '//evil.com', 'http://a.ua', 'javascript:alert(1)', '/a b', '/../x', '/api/v1/home', '#', 'https://', 'https://u:p@a.ua', '/a\\b']) {
      expect(linkProblem(bad), bad).not.toBe('')
    }
  })

  it('нове джерело міняє розділ і стандартну адресу «Усі», але не власну', () => {
    const data = { background: 'page', title: '', source: 'routes', section: 'transport', country: '', limit: 3, all_label: '', all_url: '/vezu/search', card_label: '' } as const
    expect(withSource(data, 'tours')).toMatchObject({ source: 'tours', section: 'guides', all_url: '/svit/tours' })
    expect(withSource({ ...data, all_url: '/news' }, 'tours').all_url).toBe('/news')
  })

  it('абзаци не губляться під час набору', () => {
    for (const text of ['', 'а', 'а\n', 'а\n\n', 'а\n\n\n', 'а\n\nб\nв']) expect(joinParagraphs(splitParagraphs(text))).toBe(text)
  })

  it('помилка називає блок і елемент', () => {
    const error = { block_type: 'tiles' as const, field: 'url', code: 'required', message: '' }
    expect(errorPlace(content('active'), { ...error, block_id: 'tiles', item_id: 't0' })).toBe('Плитки напрямків → Плитка t0')
    expect(errorPlace(content(), { ...error, block_id: 'header', item_id: 'vezu' })).toBe('Шапка → Перевезення')
    expect(errorPlace(content(), { ...error, block_id: 'quote' })).toBe('Цитата')
    expect(isStaleError(content('active'), { ...error, block_id: 'tiles', item_id: 't0' })).toBe(false)
    expect(isStaleError(content(), { ...error, block_id: 'tiles', item_id: 't0' })).toBe(true)
    expect(isStaleError(content(), { ...error, block_id: 'quote' })).toBe(false)
  })
})
