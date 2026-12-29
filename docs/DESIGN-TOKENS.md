# Дизайн-токены сайта

Источник истины: `apps/web/app/globals.css` — единственный файл стилей, который подключает Next.js. `packages/*/src/styles/theme.css` — копии от прежней Vite-сборки: их импортируют только `bootstrap.tsx`, которые `apps/web` не использует. Править их не нужно.

Правила оформления: `docs/home/RULES.md`. Единый вид введён 2026-12-29, шаг 1 `docs/ROADMAP-HOME.md`. Контраст посчитан по WCAG 2.x.

## Единое оформление

| Токен | Значение | Утилиты | Назначение |
|---|---|---|---|
| `--color-frame` | teal 25% | `border-frame` | Рамка блоков, карточек, превью |
| `--color-tint` | `#edfafa` | `bg-tint` | Фон под курсором |
| `--color-tint-active` | `#d9f3f1` | `bg-tint-active` | Фон при нажатии |
| `--color-mint` | `#e3f6f4` | `bg-mint` | Светлые полосы и панели главной (`background: "mint"`) |
| `--color-teal-deep` | `#087e79` | `bg-teal-deep`, `text-teal-deep` | Кнопки, стрелки |
| `--color-teal-deep-hover` | `#006963` | `bg-teal-deep-hover` | Кнопка под курсором |
| `--color-teal-deep-active` | `#00544f` | `bg-teal-deep-active` | Кнопка при нажатии |
| `--color-teal` | `#2cb2ab` | `bg-teal` | Метки |

### Классы

| Класс | Что даёт |
|---|---|
| `.card` | Блок: белый фон, рамка, радиус 24px, отступ 16px |
| `.card-flat` | То же без отступа |
| `.preview` | Мини-карточка или фото с отступом от края блока: рамка, радиус 16px, обрезка |
| `clickable` | Только поведение: фон под курсором и при нажатии, фокус. Ставится рядом с `.card` или `.preview` |
| `clickable-link` | Ссылка внутри `clickable`, растянутая на весь блок |
| `clickable-photo` | Плитка, целиком закрытая фото: под курсором бирюзовая вуаль |
| `.btn-primary`, `.btn-accent` | Главная кнопка: изумрудная заливка. Классы одинаковы, в новом коде — `.btn-primary` |
| `.btn-secondary` | Белая кнопка, рамка цвета текста, текст изумрудный |
| `.btn-ghost` | Кнопка без рамки |
| `.btn-danger` | Добавляется к кнопке удаления: красная заливка у `.btn-primary`, красные рамка и текст у остальных |
| `.nav-arrow` | Круглая кнопка-стрелка 44px; размер меняется через `h-* w-*` |
| `.link-more` | Ссылка перехода «Усі →» |
| `.badge-teal` | Метка: «Новинка», «Хіт», «Популярне», «Незабаром» |
| `.input` | Поле: серая рамка, под курсором бледный фон, в фокусе изумрудная рамка |

### Правила

- **Hover** меняет только фон. Не добавлять `hover:border-*`, `hover:shadow-*`, `hover:-translate-*`, `group-hover:scale-*`, `group-hover:text-*`.
- **Двойная обводка.** `.card` и `.card-flat` внутри другой карточки сами теряют рамку и получают фон `page`. Самодельная рамка (`border border-border`) этого не умеет, поэтому её нужно заменить классом. Фото впритул к краям карточки рамки не имеет; `.preview` внутри карточки рамку сохраняет, как в эталоне.
- **Цвет со смыслом.** Утилиты (`border-amber-200 bg-amber-50`) сильнее `.card` и остаются.
- `clickable` не ставить на неактивные плитки («Незабаром») и на карточки без перехода.
- `clickable` не виден под градиентом (`bg-linear-*`) и под непрозрачным фоном детей: такой фон у детей убрать.
- Кнопкам поверх `clickable-link` нужно `relative z-10`, иначе клик уйдёт в ссылку.
- `text-teal` на белом слабый (2.6:1). Для текста и стрелок — `text-teal-deep`.
- Фокус: контур 2px `teal-deep`, у кнопок с белой прокладкой. В `/servis` контур остаётся `ink`, у `.vezu-btn` и `.vezu-focus` — жёлтый 3px.

### Чем заменить (шаг 2)

| Сейчас в `.tsx` | Заменить на |
|---|---|
| `rounded-* border border-border/divider/stone-200/[#173942]/7 bg-surface` у блока | `card` или `card-flat` |
| `rounded-2xl bg-surface` + `hover:shadow-*` у карточки-ссылки | `card-flat clickable` (с фото: добавить `overflow-hidden`) |
| `card` + `hover:shadow-*`, `hover:bg-sand-*`, `hover:-translate-*`, `hover:border-teal*`, `hover:border-brand-*` | `card clickable`, остальное убрать |
| Мини-карточка или фото с отступом и своей рамкой | `preview`, если есть переход — `preview clickable` |
| Плитка-фото с подписью поверх (`PopularDestinationsRow`) | `clickable-photo` + `border border-frame` |
| `after:absolute after:inset-0` на ссылке карточки | `clickable-link`, на карточке `clickable` |
| Кнопка из `bg-ink` / `bg-teal` + `hover:bg-teal-dark` | `btn-primary` |
| Кнопка `border` + `hover:border-teal*` | `btn-secondary` |
| `text-red-*` / `bg-red-*` на `btn-*` | `btn-danger` |
| `ARROW` в `Carousel`, `NAV` в `PhotoGallery`, стрелки `PublicDateCalendar`, `CountriesDirectory` | `nav-arrow` |
| `text-ink`, `text-[#667677]`, `text-brand-*` у `→` и шевронов | `text-teal-deep` |
| Текстовая ссылка «Усі …→» (`link-accent`, `text-brand-*`) | `link-more` |
| `badge-teal` + `rounded-md px-1.5 text-[10px]`, самодельные `rounded-full bg-teal/bg-ink … text-xs` | `badge-teal` без переопределений |
| `hover:bg-sand-*` у кликабельных строк, пунктов меню и полей | `hover:bg-tint transition-colors` |

Счётчики непрочитанного, шаги, выбранные дни календаря и кнопки мессенджеров метками и кнопками в этом смысле не считаются.

## Цвета

Токены Tailwind v4 в `@theme`. Класс вида `text-teal`, `bg-page`, `border-border` генерируется из имени токена.

| Группа | Токен (класс) | Hex | Назначение |
|---|---|---|---|
| Текст | `ink` (`text-ink`) | `#060606` | Основной текст, заголовки |
| Текст | `ink-soft` | `#020202` | Резерв, в компонентах почти не используется |
| Текст | `muted` (`text-muted`) | `#636363` | Вторичный текст, описания, подписи карточек |
| Текст | `muted-light` (`text-muted-light`) | `#979797` | Placeholder полей, дата в журнале (только декоративный текст) |
| Фон | `page` (`bg-page`) | `#fafafa` | Фон страницы |
| Фон | `surface` (`bg-surface`) | `#ffffff` | Карточки, поля, модальные окна |
| Фон | `sand-100` / `divider` (`bg-sand-100`, `border-divider`) | `#f5f5f5` | Разделители, заглушки фото |
| Фон | `sand-50` (`bg-sand-50`) | `#fafafa` | Панели-подложки (совпадает с `page`) |
| Граница | `border` (`border-border`) | `#dddddd` | Рамка полей |
| Акцент | `teal` (`bg-teal`, `text-teal`) | `#2cb2ab` | Метки `badge-teal`, иконки-признаки, декоративные линии |
| Акцент | `teal-dark` (`bg-teal-dark`) | `#239a94` | Старый hover, в новом коде не использовать |
| Бренд | `brand-500` / `brand-600` (`text-brand-500`, `border-brand-500`) | `#fb7036` | Звёздочка рейтинга, рамки-выноски |
| Бренд | `brand-700` (`text-brand-700`) | `#c95a2b` | Hover ссылок и текста на бренд-фоне |
| Бренд | `brand-50` (`bg-brand-50`) | `#fff5f0` | Фон иконок, плашка «Сбросить», подложка заглушек |
| Бренд | `brand-100` (`bg-brand-100`) | `#ffe8dc` | Hover плашек, градиент заглушки фото |
| Служебные | `stone-500`, `stone-700`, `stone-900` | Tailwind default | Подсказки форм и текст legal-страниц (вне основной палитры) |

Для каталога и бизнеса основная пара — `ink` на `surface`/`page` и `muted` на `surface`. Teal и brand — акценты, а не носители текста.

## Шрифты

| Роль | Семейство | Веса | Где |
|---|---|---|---|
| Заголовки | `MTS Extended` (`font-display`) | 500, 700 (`@font-face`) | `h1`, `h2`, `h3` (uppercase, `font-medium`), `.section-title` |
| Текст | `Rubik` (`font-sans`) | по умолчанию | `body`: 16px, line-height 1.45, letter-spacing 0 |

Замечание: `.section-title` и `.section-title-sm` используют `font-semibold` (600), но файлы шрифта есть только для 500 и 700. Браузер выберет ближайший вес. Если нужен именно 600, это надо решать отдельно.

## Радиусы

| Токен / класс | Значение | Где |
|---|---|---|
| `rounded-xl` | 12px | кнопки (`.btn-*`), поля (`.input`), плашки фильтров (`CatalogFilters`) |
| `rounded-3xl` / `.card`, `.card-flat` | 24px | все карточки и блоки, `.journal-card`, `.cta-panel`, `.forum-*`, `.leaflet-map` |
| `rounded-[28px]` | 28px | устарел: `BusinessCard` и другие места в `.tsx` до шага 2 |
| `rounded-full` | — | `.badge-teal`, `.nav-arrow` |
| `rounded-md` | 6px | плашка «Перевірено» в карточке |
| `rounded-2xl` | 16px | `.preview`, `.category-tile` на телефоне, `.leaflet-map-sm` (карта 280px), `.excursion-parus-comfort__card` |

## Тени

| Состояние | Значение | Класс / пример |
|---|---|---|
| Покой | `0 2px 10px rgba(0,0,0,0.04)` | `shadow-[0_2px_10px_rgba(0,0,0,0.04)]` в `BusinessCard`, `.journal-card`, `.location-panel` |
| Hover | тень не меняется | — |

Тени только нейтральные, цветных нет.

## Кнопки

Все кнопки: `inline-flex`, `min-h-10` (40px), `rounded-xl`, `px-3 py-1`, `text-base` (16px), `font-medium`, `letter-spacing: -0.02em`.

| Класс | Фон / текст | Состояние hover | Фокус | Где |
|---|---|---|---|---|
| `.btn-primary`, `.btn-accent` | `teal-deep` / белый | `teal-deep-hover` | контур `teal-deep` | главное действие: «Додати себе в каталог», «Зберегти» |
| `.btn-secondary` | `surface` / `teal-deep`, рамка цвета текста | `tint` | контур `teal-deep` | «Скасувати», «Показати ще» |
| `.btn-ghost` | прозрачный / `teal-deep` | `tint` | контур `teal-deep` | ссылочные действия в шапке и списках |
| `+ .btn-danger` | `red-700` / белый или белый / `red-700` | `red-800` или `red-50` | контур `teal-deep` | удаление, отклонение |

Фокус с клавиатуры в каталоге задаётся классом `FOCUS_RING` (`packages/discover/src/components/catalog/focusRing.ts`): `outline 2px ink`, отступ 2px. Этот класс надо использовать для новых интерактивных элементов.

## Сетка и контейнер

| Элемент | Классы | Колонки |
|---|---|---|
| Контейнер раздела | `.container-site`: `max-w-365` (1460px), `px-5` (20px), `md:px-7.5` (30px) | — |
| Карточки бизнесов (`CatalogPage`, `GRID`) | `grid gap-4 md:grid-cols-2 xl:grid-cols-4` | 1 / 2 (от 768px) / 4 (от 1280px) |
| Сетка категорий (`CategoryGrid`) | `grid grid-cols-2 gap-2.5 md:grid-cols-3 md:gap-3 xl:grid-cols-4` | 2 / 3 / 4 |
| Фильтры | `grid gap-3 md:grid-cols-2 xl:flex xl:items-end` | 1 / 2 / строка |
| Галерея бизнеса | `grid grid-cols-4 gap-2 sm:grid-cols-6 md:grid-cols-8` | 4 / 6 / 8 |
| Форма бизнеса | `grid gap-4 sm:grid-cols-2` | 1 / 2 |

Брейкпоинты Tailwind по умолчанию: `sm` 640px, `md` 768px, `xl` 1280px. Проверка на 375 / 768 / 1440px. Вёрстка mobile-first.

## Поля

`.input`: `rounded-xl`, рамка `border`, `px-4 py-3`, текст 16px (меньше вызывает масштабирование на iOS), placeholder `muted-light`, под курсором фон `tint`, фокус: рамка `teal-deep` и кольцо `teal/25`. Подпись: `.form-field-label` (`text-base font-medium`), подсказка: `.form-field-hint` (`text-base stone-500`).

## Контраст

Проверка по WCAG 2.x. Порог для обычного текста 4.5:1, для крупного текста (от 24px или 18.66px жирного) и для элементов интерфейса и иконок-носителей смысла 3:1.

| Пара | Коэффициент | Результат | Где используется |
|---|---|---|---|
| `ink` на `surface` | 20.26 | AA текст | основной текст |
| `ink` на `brand-100` | 17.20 | AA текст | плашки |
| белый на `teal-deep` | 4.92 | AA текст | `.btn-primary` |
| `teal-deep` на `tint` | 4.60 | AA текст | hover `.btn-secondary` |
| белый на `ink` | 20.26 | AA текст | `.cta-panel` |
| `muted` на `surface` | 6.01 | AA текст | описания, подписи |
| `muted` на `page` | 5.76 | AA текст | описания на фоне страницы |
| `teal` на `ink` | 7.78 | AA текст | не используется, для справки |
| `brand-700` на `brand-50` | 3.93 | только крупный текст и UI 3:1 | hover ссылок на плашках |
| `brand-700` на `surface` | 4.22 | только крупный текст и UI 3:1 | hover ссылок |
| `teal-dark` на `surface` | 3.43 | только крупный текст и UI 3:1 | не используется для текста |
| **белый на `teal`** | **2.60** | **не проходит** | `.badge-teal`: так задано эталоном, текст полужирный |
| **`teal` на `surface`** | **2.60** | **не проходит** | `text-teal` в `.excursion-parus-link`, иконки-признаки в карточке (галочка «Перевірено», глобус) |
| **`muted-light` на `surface`** | **2.92** | **не проходит** | placeholder, `.journal-card__date`; допустим только для декора |
| **`muted-light` на `page`** | **2.80** | **не проходит** | то же на фоне страницы |
| **`brand-500` на `surface`** | **2.81** | **не проходит** | `text-brand-600` в `.tsx` |
| **белый на `brand-500`** | **2.81** | **не проходит** | нигде не используется, не применять |
| **рамка `border` `#dddddd` на `surface`** | **1.36** | **не проходит 3:1** | рамки полей; текст внутри читается, но граница слабая |

Как пользоваться:

- для текста на белом и `page` брать `ink` или `muted`;
- кнопки с текстом брать `.btn-primary` или `.btn-secondary`;
- `teal` и `brand-500` только как декор, рамка или иконка рядом с текстом, который сам проходит;
- `muted-light` не использовать для смысла: placeholder и дата выводятся как вспомогательный текст.

Открыто, решает разработчик: белый на teal в значке группы на карте (`.gaido-cluster`) и нужна ли более плотная рамка у `.input`.

## Что учесть сверх таблиц карты

- `.section-title` и `.section-title-sm` используют вес 600, которого нет в `@font-face` (только 500 и 700).

## Проверено на шаге 1.7

- Фокус с клавиатуры виден в каталоге, на странице бизнеса и в кабинете; с 2026-12-29 у `.input` это рамка `teal-deep` и кольцо `teal/25`.
- Галочка «Перевірено» и значок «Онлайн» стоят рядом с подписью, поэтому цвет teal у них декоративный.
