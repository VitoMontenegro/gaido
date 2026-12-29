import type { HomeBlock, HomeBlockData, HomeCollectionSource, HomeFooter, HomeLink, HomeTile, HomeTileState } from '@gaido/api-client/api/types/home'
import { cn } from '@gaido/ui-primitives/cn'
import { closedSections, COLLECTION_SOURCES, joinParagraphs, sectionDependents, SECTION_NAMES, splitParagraphs, withSource } from '../../lib/homeEditor'
import { useEditor, useField } from './context'
import { BackgroundField, CountryField, IconField, LimitField, SectionField, SelectField, TextField, UrlField } from './fields'
import HomePhotoField, { PHOTO_SPECS } from './HomePhotoField'
import ItemList from './ItemList'

type FormProps<K extends keyof HomeBlockData> = { data: HomeBlockData[K]; set: (patch: Partial<HomeBlockData[K]>) => void }

const PAIR = 'grid gap-4 sm:grid-cols-2'
const NO_PHOTO = { url: '', focus_x: 50, focus_y: 50 }

export function LinksField({ field, label, links, onChange, addLabel = 'Додати посилання', note }: {
  field: string
  label: string
  links: HomeLink[]
  onChange: (links: HomeLink[]) => void
  addLabel?: string
  note?: (link: HomeLink) => string
}) {
  return (
    <ItemList
      field={field}
      label={label}
      items={links}
      onChange={onChange}
      idPrefix="link"
      addLabel={addLabel}
      create={(id): HomeLink => ({ id, visible: true, section: '', label: '', url: '' })}
      name={(link) => link.label}
    >
      {(link, update) => (
        <>
          {note?.(link) && <p className="text-sm text-muted">{note(link)}</p>}
          <div className={PAIR}>
            <TextField field="label" label="Напис" value={link.label} onChange={(v) => update({ label: v })} />
            <UrlField field="url" label="Адреса" value={link.url} onChange={(url) => update({ url })} />
          </div>
          <SectionField value={link.section} onChange={(section) => update({ section })} />
        </>
      )}
    </ItemList>
  )
}

function HeroForm({ data, set }: FormProps<'hero'>) {
  return (
    <>
      <TextField field="eyebrow" label="Напис над заголовком" value={data.eyebrow} onChange={(eyebrow) => set({ eyebrow })} />
      <TextField field="title" label="Заголовок" value={data.title} onChange={(title) => set({ title })} />
      <TextField field="text" label="Текст" multiline value={data.text} onChange={(text) => set({ text })} />
      <HomePhotoField
        image={data.image}
        spec={PHOTO_SPECS.hero}
        note="На компʼютері лівий край фото розчиняється в темному тлі під текстом: головне тримайте праворуч і вище від низу, який закривають плитки."
        onChange={(image) => set({ image })}
      />
    </>
  )
}

const TILE_STATES: { value: HomeTileState; label: string; text: string }[] = [
  { value: 'hidden', label: 'Приховано', text: 'Плитки на сторінці немає, розділ закрито.' },
  { value: 'soon', label: 'Незабаром', text: 'Іконка, назва й мітка без переходу. Фото лишається тут. Розділ закрито.' },
  { value: 'active', label: 'Активно', text: 'Фото, текст і кнопка. Потрібні фото, його опис, адреса й напис на кнопці.' },
]

function TileState({ tile, onChange }: { tile: HomeTile; onChange: (state: HomeTileState) => void }) {
  const { content } = useEditor()
  const { id, error, touch } = useField('state')
  const lost = sectionDependents(content, tile.section)
  const closed = closedSections(content).has(tile.section)
  return (
    <fieldset className="space-y-2">
      <legend className="text-sm font-medium text-ink">Стан плитки</legend>
      <div className="grid gap-2 lg:grid-cols-3">
        {TILE_STATES.map((s) => (
          <label
            key={s.value}
            className={cn(
              'flex cursor-pointer gap-2 rounded-xl border bg-surface p-3 transition-colors hover:bg-tint has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-teal-deep',
              tile.state === s.value ? 'border-teal-deep bg-tint' : 'border-border',
            )}
          >
            <input
              type="radio"
              name={id}
              className="mt-1 h-4 w-4 shrink-0 accent-teal-deep"
              checked={tile.state === s.value}
              onChange={() => {
                touch()
                onChange(s.value)
              }}
            />
            <span>
              <span className="block font-medium">{s.label}</span>
              <span className="block text-sm text-muted">{s.text}</span>
            </span>
          </label>
        ))}
      </div>
      {error && <p className="text-sm text-red-700">{error}</p>}
      {lost.length > 0 && (
        <div className={cn('rounded-xl border px-3 py-2 text-sm', closed ? 'border-amber-200 bg-amber-50 text-amber-900' : 'border-frame bg-surface text-muted')}>
          <p>{closed ? 'Розділ закрито, тому разом із плиткою на головній не показуються:' : 'Якщо плитка не активна, разом із нею з головної зникають:'}</p>
          <ul className="mt-1 list-disc pl-5">
            {lost.map((text, i) => <li key={i}>{text}</li>)}
          </ul>
        </div>
      )}
    </fieldset>
  )
}

function TilesForm({ data, set }: FormProps<'tiles'>) {
  return (
    <>
      <BackgroundField value={data.background} onChange={(background) => set({ background })} />
      <ItemList
        field="items"
        label="Плитки"
        items={data.items}
        onChange={(items) => set({ items })}
        idPrefix="tile"
        addLabel="Додати плитку"
        deleteNote="Щоб закрити розділ, не видаляйте плитку, а оберіть «Приховано»: розділ без плитки вважається відкритим."
        create={(id): HomeTile => ({ id, section: '', state: 'hidden', title: '', text: '', icon: 'compass', badge: 'Незабаром', button_label: '', url: '', image: { desktop: NO_PHOTO, mobile: NO_PHOTO, alt: '' } })}
        name={(tile) => tile.title}
        badge={(tile) => (
          <span className={tile.state === 'active' ? 'badge-teal' : 'text-sm text-muted'}>{TILE_STATES.find((s) => s.value === tile.state)?.label}</span>
        )}
      >
        {(tile, update) => (
          <>
            <TileState tile={tile} onChange={(state) => update({ state })} />
            <SectionField
              value={tile.section}
              hint="За цим розділом визначається, що зникає з головної разом із плиткою."
              onChange={(section) => update({ section })}
            />
            <TextField field="title" label="Назва" value={tile.title} onChange={(title) => update({ title })} />
            <TextField field="text" label="Опис" hint="На телефоні не показується." multiline rows={2} value={tile.text} onChange={(text) => update({ text })} />
            <div className={PAIR}>
              <TextField field="button_label" label="Напис на кнопці" value={tile.button_label} onChange={(button_label) => update({ button_label })} />
              <UrlField field="url" label="Адреса" value={tile.url} onChange={(url) => update({ url })} />
            </div>
            <div className={PAIR}>
              <IconField value={tile.icon} onChange={(icon) => update({ icon })} />
              <TextField field="badge" label="Мітка" hint="Видно лише у стані «Незабаром»." value={tile.badge} onChange={(badge) => update({ badge })} />
            </div>
            <HomePhotoField image={tile.image} spec={PHOTO_SPECS.tile} onChange={(image) => update({ image })} />
          </>
        )}
      </ItemList>
    </>
  )
}

function AboutForm({ data, set }: FormProps<'about'>) {
  return (
    <>
      <BackgroundField value={data.background} onChange={(background) => set({ background })} />
      <div className={PAIR}>
        <TextField field="eyebrow" label="Напис над заголовком" value={data.eyebrow} onChange={(eyebrow) => set({ eyebrow })} />
        <TextField field="title" label="Заголовок" value={data.title} onChange={(title) => set({ title })} />
      </div>
      <TextField field="lead" label="Вступ" multiline value={data.lead} onChange={(lead) => set({ lead })} />
      <TextField
        field="paragraphs"
        label="Текст"
        hint="Абзаци розділяйте порожнім рядком. В абзаці до 2000 знаків."
        multiline
        rows={9}
        maxLength={20000}
        value={joinParagraphs(data.paragraphs)}
        onChange={(text) => set({ paragraphs: splitParagraphs(text) })}
      />
      <TextField field="mission_title" label="Заголовок місії" value={data.mission_title} onChange={(mission_title) => set({ mission_title })} />
      <TextField field="mission" label="Місія" hint="Після заголовка місії тире ставиться само." multiline rows={4} value={data.mission} onChange={(mission) => set({ mission })} />
      <HomePhotoField image={data.image} spec={PHOTO_SPECS.about} onChange={(image) => set({ image })} />
    </>
  )
}

function QuoteForm({ data, set }: FormProps<'quote'>) {
  return (
    <>
      <BackgroundField panel value={data.background} onChange={(background) => set({ background })} />
      <TextField field="text" label="Цитата" multiline rows={4} value={data.text} onChange={(text) => set({ text })} />
    </>
  )
}

function AudienceForm({ data, set }: FormProps<'audience'>) {
  return (
    <>
      <BackgroundField value={data.background} onChange={(background) => set({ background })} />
      <TextField field="title" label="Заголовок" value={data.title} onChange={(title) => set({ title })} />
      <ItemList
        field="items"
        label="Картки"
        items={data.items}
        onChange={(items) => set({ items })}
        idPrefix="card"
        addLabel="Додати картку"
        create={(id) => ({ id, visible: true, icon: 'users', title: '', text: '' })}
        name={(item) => item.title}
      >
        {(item, update) => (
          <>
            <TextField field="title" label="Назва" value={item.title} onChange={(title) => update({ title })} />
            <TextField field="text" label="Текст" multiline value={item.text} onChange={(text) => update({ text })} />
            <IconField value={item.icon} onChange={(icon) => update({ icon })} />
          </>
        )}
      </ItemList>
      <TextField field="note_title" label="Заголовок примітки" value={data.note_title} onChange={(note_title) => set({ note_title })} />
      <TextField field="note" label="Примітка" multiline value={data.note} onChange={(note) => set({ note })} />
    </>
  )
}

const SOURCES = (Object.keys(COLLECTION_SOURCES) as HomeCollectionSource[]).map((value) => ({ value, label: COLLECTION_SOURCES[value].label }))

function CollectionForm({ data, set }: FormProps<'collection'>) {
  return (
    <>
      <p className="text-sm text-muted">
        Картки беруться з каталогу: найновіші опубліковані записи. Фото й текст картки змінюйте в самому записі.
        Коли записів немає або плитка розділу «{SECTION_NAMES[COLLECTION_SOURCES[data.source].section]}» не активна, блока на сторінці немає.
      </p>
      <TextField field="title" label="Заголовок" value={data.title} onChange={(title) => set({ title })} />
      <div className={PAIR}>
        <SelectField field="source" label="Джерело" value={data.source} options={SOURCES} onChange={(source) => set(withSource(data, source))} />
        <LimitField label="Найбільше карток" value={data.limit} onChange={(limit) => set({ limit })} />
        <CountryField value={data.country} onChange={(country) => set({ country })} />
        <BackgroundField value={data.background} onChange={(background) => set({ background })} />
        <TextField field="all_label" label="Напис «Усі»" value={data.all_label} onChange={(all_label) => set({ all_label })} />
        <UrlField field="all_url" label="Адреса «Усі»" value={data.all_url} onChange={(all_url) => set({ all_url })} />
      </div>
      {data.source !== 'routes' && (
        <TextField field="card_label" label="Підпис унизу картки" hint="Видно, коли в записі немає ціни." value={data.card_label} onChange={(card_label) => set({ card_label })} />
      )}
    </>
  )
}

function ReviewsForm({ data, set }: FormProps<'reviews'>) {
  return (
    <>
      <p className="text-sm text-muted">Найновіші схвалені відгуки з усіх відкритих розділів. Без відгуків блока на сторінці немає.</p>
      <TextField field="title" label="Заголовок" value={data.title} onChange={(title) => set({ title })} />
      <div className={PAIR}>
        <LimitField label="Найбільше відгуків" value={data.limit} onChange={(limit) => set({ limit })} />
        <BackgroundField value={data.background} onChange={(background) => set({ background })} />
      </div>
    </>
  )
}

function JoinForm({ data, set }: FormProps<'join'>) {
  return (
    <>
      <BackgroundField panel value={data.background} onChange={(background) => set({ background })} />
      <TextField field="title" label="Заголовок" value={data.title} onChange={(title) => set({ title })} />
      <TextField field="text" label="Текст" multiline value={data.text} onChange={(text) => set({ text })} />
      <LinksField field="items" label="Кнопки ролей" addLabel="Додати кнопку" links={data.items} onChange={(items) => set({ items })} />
    </>
  )
}

function FaqForm({ data, set }: FormProps<'faq'>) {
  return (
    <>
      <BackgroundField value={data.background} onChange={(background) => set({ background })} />
      <TextField field="title" label="Заголовок" value={data.title} onChange={(title) => set({ title })} />
      <ItemList
        field="items"
        label="Запитання"
        items={data.items}
        onChange={(items) => set({ items })}
        idPrefix="faq"
        addLabel="Додати запитання"
        create={(id) => ({ id, visible: true, section: '' as const, question: '', answer: '' })}
        name={(item) => item.question}
      >
        {(item, update) => (
          <>
            <TextField field="question" label="Запитання" value={item.question} onChange={(question) => update({ question })} />
            <TextField field="answer" label="Відповідь" multiline rows={5} value={item.answer} onChange={(answer) => update({ answer })} />
            <SectionField value={item.section} onChange={(section) => update({ section })} />
          </>
        )}
      </ItemList>
    </>
  )
}

export function BlockForm({ block, onChange }: { block: HomeBlock; onChange: (block: HomeBlock) => void }) {
  // Тип блока не змінюється, тому латка завжди від його ж форми.
  const set = (patch: object) => onChange({ ...block, data: { ...block.data, ...patch } } as HomeBlock)
  switch (block.type) {
    case 'hero': return <HeroForm data={block.data} set={set} />
    case 'tiles': return <TilesForm data={block.data} set={set} />
    case 'about': return <AboutForm data={block.data} set={set} />
    case 'quote': return <QuoteForm data={block.data} set={set} />
    case 'audience': return <AudienceForm data={block.data} set={set} />
    case 'collection': return <CollectionForm data={block.data} set={set} />
    case 'reviews': return <ReviewsForm data={block.data} set={set} />
    case 'join': return <JoinForm data={block.data} set={set} />
    case 'faq': return <FaqForm data={block.data} set={set} />
  }
}

export function HeaderForm({ links, onChange }: { links: HomeLink[]; onChange: (links: HomeLink[]) => void }) {
  return (
    <LinksField
      field="links"
      label="Пункти меню"
      addLabel="Додати пункт"
      links={links}
      onChange={onChange}
      note={(link) => (link.id === 'login' ? 'Це пункт входу. Тому, хто вже увійшов, замість нього показується кабінет.' : '')}
    />
  )
}

export function FooterForm({ footer, onChange }: { footer: HomeFooter; onChange: (footer: HomeFooter) => void }) {
  const set = (patch: Partial<HomeFooter>) => onChange({ ...footer, ...patch })
  const setContacts = (patch: Partial<HomeFooter['contacts']>) => set({ contacts: { ...footer.contacts, ...patch } })
  return (
    <>
      <TextField field="tagline" label="Напис під логотипом" value={footer.tagline} onChange={(tagline) => set({ tagline })} />
      <ItemList
        field="columns"
        label="Колонки"
        items={footer.columns}
        onChange={(columns) => set({ columns })}
        idPrefix="column"
        addLabel="Додати колонку"
        create={(id) => ({ id, visible: true, title: '', links: [] })}
        name={(column) => column.title}
        nested={(column) => column.links.map((l) => l.id)}
      >
        {(column, update) => (
          <>
            <TextField field="title" label="Назва колонки" value={column.title} onChange={(title) => update({ title })} />
            <LinksField field="links" label="Посилання колонки" links={column.links} onChange={(links) => update({ links })} />
          </>
        )}
      </ItemList>
      <div className={PAIR}>
        <TextField field="contacts.title" label="Назва колонки контактів" value={footer.contacts.title} onChange={(title) => setContacts({ title })} />
        <TextField field="contacts.email" type="email" label="Email" value={footer.contacts.email} onChange={(email) => setContacts({ email })} />
      </div>
      <LinksField field="contacts.links" label="Посилання в контактах" links={footer.contacts.links} onChange={(links) => setContacts({ links })} />
      <LinksField field="legal" label="Нижній рядок" links={footer.legal} onChange={(legal) => set({ legal })} />
      <div className={PAIR}>
        <TextField field="copyright" label="Копірайт" hint="Знак © і рік додаються самі." value={footer.copyright} onChange={(copyright) => set({ copyright })} />
        <TextField field="top_label" label="Кнопка вгору" value={footer.top_label} onChange={(top_label) => set({ top_label })} />
      </div>
    </>
  )
}
