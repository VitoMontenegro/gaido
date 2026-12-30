/** Розділи, з якими повʼязані плитки, підбірки, кнопки та посилання. Порожній рядок — без розділу. */
export type HomeSection = '' | 'guides' | 'transport' | 'services' | 'hotels' | 'flights' | 'insurance'
export type HomeBackground = 'white' | 'mint' | 'page'
export type HomeTileState = 'hidden' | 'soon' | 'active'
export type HomeCollectionSource = 'excursions' | 'tours' | 'routes' | 'specialists'

/** url — ключ медіасховища, шлях /images/… або https. Фокус — відсотки від лівого верхнього кута. */
export type BannerPage = 'home' | 'svit' | 'servis'
export type PhotoCrop = { x: number; y: number; width: number; height: number }
export type HomePhoto = {
  url: string
  focus_x: number
  focus_y: number
  original_url?: string
  crop?: PhotoCrop
}
/** Порожній mobile.url означає «те саме фото, що й для компʼютера». */
export type HomeImage = { desktop: HomePhoto; mobile: HomePhoto; alt: string }

export type HomeLink = { id: string; visible: boolean; section: HomeSection; label: string; url: string }

export type HomeTile = {
  id: string
  section: HomeSection
  state: HomeTileState
  title: string
  text: string
  icon: string
  badge: string
  button_label: string
  url: string
  image: HomeImage
}

export type HomeAudienceItem = { id: string; visible: boolean; icon: string; title: string; text: string }
export type HomeFaqItem = { id: string; visible: boolean; section: HomeSection; question: string; answer: string }

export type HomeBlockData = {
  hero: { eyebrow: string; title: string; text: string; image: HomeImage }
  tiles: { background: HomeBackground; items: HomeTile[] }
  about: {
    background: HomeBackground
    eyebrow: string
    title: string
    lead: string
    paragraphs: string[]
    mission_title: string
    mission: string
    image: HomeImage
  }
  quote: { background: HomeBackground; text: string }
  audience: { background: HomeBackground; title: string; items: HomeAudienceItem[]; note_title: string; note: string }
  collection: {
    background: HomeBackground
    title: string
    source: HomeCollectionSource
    section: HomeSection
    /** slug країни; порожньо — без фільтра. */
    country: string
    limit: number
    all_label: string
    all_url: string
    card_label: string
  }
  reviews: { background: HomeBackground; title: string; limit: number }
  join: { background: HomeBackground; title: string; text: string; items: HomeLink[] }
  faq: { background: HomeBackground; title: string; items: HomeFaqItem[] }
}

export type HomeBlockType = keyof HomeBlockData

/** Блок певного типу; без параметра — розмічене обʼєднання: перевірка type уточнює data. */
export type HomeBlock<T extends HomeBlockType = HomeBlockType> = {
  [K in T]: { id: string; type: K; visible: boolean; data: HomeBlockData[K] }
}[T]

export type HomeFooterColumn = { id: string; visible: boolean; title: string; links: HomeLink[] }

export type HomeFooter = {
  tagline: string
  columns: HomeFooterColumn[]
  contacts: { title: string; email: string; links: HomeLink[] }
  legal: HomeLink[]
  copyright: string
  top_label: string
}

export type HomePageContent = {
  blocks: HomeBlock[]
  header: { links: HomeLink[] }
  footer: HomeFooter
}

/** Відповідь GET /api/v1/home: приховане та закриті розділи вже прибрано. */
export type HomePagePayload = HomePageContent & {
  /** 0 — діють тексти за замовчуванням. */
  revision: number
  published_at: string | null
  /** Чи показує /svit власний блок «Про нас». */
  svit_about_visible: boolean
}

/** Для шапки й підвалу block_id — 'header' і 'footer'. */
export type HomeFieldError = {
  block_id: string
  block_type: HomeBlockType | 'header' | 'footer'
  item_id?: string
  field: string
  code: string
  message: string
}

export type HomeDraft = {
  /** default — у БД порожньо, published — чернетки немає, draft — є неопубліковані зміни. */
  status: 'default' | 'published' | 'draft'
  /** Передається назад під час збереження, публікації та відновлення. */
  revision: number
  author: string
  updated_at: string | null
  content: HomePageContent
  /** Той самий зміст, яким його побачить відвідувач. */
  preview: HomePageContent
  /** Що завадить публікації. */
  problems: HomeFieldError[]
}

export type HomeVersion = {
  id: number
  status: 'published' | 'archived'
  revision: number
  author: string
  created_at: string
  updated_at: string
  published_at: string
}

export type HomeSettings = { svit_about_visible: boolean }

/** details помилки 409 REVISION_CONFLICT. */
export type HomeConflict = { revision: number; author: string; updated_at: string }

/** null — ціну не вказано. */
export type HomeFeedPrice = { amount: number; currency: string } | null

/** url — готова адреса від кореня сайту, image_url — ключ медіасховища або адреса; буває порожнім. */
export type HomeExcursionCard = {
  id: number
  url: string
  title: string
  image_url: string
  place: string
  duration_minutes: number
  price: HomeFeedPrice
}

export type HomeTourCard = Omit<HomeExcursionCard, 'duration_minutes'> & { duration_days: number }

export type HomeRouteCard = {
  id: number
  url: string
  /** «Київ → Варшава» */
  title: string
  from: string
  to: string
  carrier: string
  /** Порожньо, якщо перевізник не вказав автомобіль; тоді порожній і vehicle_label. */
  vehicle_type: '' | 'bus' | 'minibus' | 'minivan' | 'car'
  vehicle_label: string
}

export type HomeSpecialistCard = {
  id: number
  url: string
  name: string
  specialization: string
  image_url: string
  place: string
}

export type HomeFeedCards = {
  excursions: HomeExcursionCard
  tours: HomeTourCard
  routes: HomeRouteCard
  specialists: HomeSpecialistCard
}

/** Розмічене обʼєднання: перевірка source уточнює items. id збігається з id блока в GET /home. */
export type HomeFeedCollection = {
  [S in HomeCollectionSource]: { id: string; source: S; failed: boolean; items: HomeFeedCards[S][] }
}[HomeCollectionSource]

export type HomeFeedReview = {
  /** Унікальний серед усіх розділів. */
  id: string
  section: 'guides' | 'transport' | 'services'
  section_label: string
  author_name: string
  rating: number
  text: string
  created_at: string
}

/** Відповідь GET /api/v1/home/feed. Порожні items при failed: false — записів немає. */
export type HomeFeed = {
  collections: HomeFeedCollection[]
  /** null — блок відгуків приховано. failed — не відповів хоча б один розділ, решта в items. */
  reviews: { id: string; failed: boolean; items: HomeFeedReview[] } | null
}
