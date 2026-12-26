# Дизайн-токены раздела /servis/

Источник истины: `packages/discover/src/styles/theme.css`. Если значение в дорожной карте (`docs/ROADMAP-SERVIS.md`) расходится с CSS, верен CSS. Новых цветов и шрифтов не вводить; визуал ucranianos.es не копировать.

Дата проверки: 2026-12-26, шаг 1.6. Контраст посчитан по формуле WCAG 2.x (отношение относительных яркостей), не по глазу.

## Цвета

Токены Tailwind v4 в `@theme`. Класс вида `text-teal`, `bg-page`, `border-border` генерируется из имени токена.

| Группа | Токен (класс) | Hex | Назначение |
|---|---|---|---|
| Текст | `ink` (`text-ink`) | `#060606` | Основной текст, заголовки, фон `btn-primary` |
| Текст | `ink-soft` | `#020202` | Резерв, в компонентах почти не используется |
| Текст | `muted` (`text-muted`) | `#636363` | Вторичный текст, описания, подписи карточек |
| Текст | `muted-light` (`text-muted-light`) | `#979797` | Placeholder полей, дата в журнале (только декоративный текст) |
| Фон | `page` (`bg-page`) | `#fafafa` | Фон страницы |
| Фон | `surface` (`bg-surface`) | `#ffffff` | Карточки, поля, модальные окна |
| Фон | `sand-100` / `divider` (`bg-sand-100`, `border-divider`) | `#f5f5f5` | Разделители, заглушки фото, hover у `btn-secondary` |
| Фон | `sand-50` (`bg-sand-50`) | `#fafafa` | Панели-подложки (совпадает с `page`) |
| Граница | `border` (`border-border`) | `#dddddd` | Рамка полей, кнопок `btn-secondary`, карты |
| Акцент | `teal` (`bg-teal`, `text-teal`) | `#2cb2ab` | Иконки-признаки, фон `btn-accent`, `badge-teal`, декоративные линии |
| Акцент | `teal-dark` (`bg-teal-dark`) | `#239a94` | Hover `btn-accent` |
| Бренд | `brand-500` / `brand-600` (`text-brand-500`, `border-brand-500`, `focus:border-brand-500`) | `#fb7036` | Фокус полей, звёздочка рейтинга, рамки-выноски |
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
| `rounded-3xl` / `.card`, `.card-flat` | 24px | карточки, `.leaflet-map` (карта на всю ширину) |
| `rounded-[28px]` | 28px | карточки каталога (`BusinessCard`), `.journal-card`, `.location-panel`, `.discover-offering-card`, `.discover-stats-card`, `.cta-panel`, `.category-tile` на `sm` и выше |
| `rounded-md` | 6px | бейджи (`.badge-teal`, плашка «Перевірено» в карточке) |
| `rounded-2xl` | 16px | `.category-tile` на телефоне, `.leaflet-map-sm` (карта 280px), `.excursion-parus-comfort__card` |

## Тени

| Состояние | Значение | Класс / пример |
|---|---|---|
| Покой | `0 2px 10px rgba(0,0,0,0.04)` | `shadow-[0_2px_10px_rgba(0,0,0,0.04)]` в `BusinessCard`, `.journal-card`, `.location-panel` |
| Hover | `0 12px 32px rgba(0,0,0,0.08)` и сдвиг `-translate-y-0.5` (−2px) | `hover:-translate-y-0.5 hover:shadow-[0_12px_32px_rgba(0,0,0,0.08)]` |
| Фото в статье | `0 12px 40px rgba(0,0,0,0.08)` | `.about-story__img` |

Тени только нейтральные, цветных нет.

## Кнопки

Все кнопки: `inline-flex`, `min-h-10` (40px), `rounded-xl`, `px-3 py-1`, `text-base` (16px), `font-medium`, `letter-spacing: -0.02em`.

| Класс | Фон / текст | Состояние hover | Фокус | Где |
|---|---|---|---|---|
| `.btn-primary` | `ink` / белый | `#383838` | ring `ink/20` | главное действие: «Додати себе в каталог», «Зберегти» |
| `.btn-accent` | `teal` / белый | `teal-dark` | ring `brand-500/30` | вторичное действие с акцентом; **контраст не проходит** (см. ниже) |
| `.btn-secondary` | `surface` / `ink`, рамка `border` | `sand-100` | — | «Скасувати», «Показати ще» |
| `.btn-ghost` | прозрачный / `ink` | цвет `muted` | — | ссылочные действия в шапке и списках |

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

`.input`: `rounded-xl`, рамка `border`, `px-4 py-3`, текст 16px (меньше вызывает масштабирование на iOS), placeholder `muted-light`, фокус: рамка `brand-500` и кольцо `brand-50`. Подпись: `.form-field-label` (`text-base font-medium`), подсказка: `.form-field-hint` (`text-base stone-500`).

## Контраст

Проверка по WCAG 2.x. Порог для обычного текста 4.5:1, для крупного текста (от 24px или 18.66px жирного) и для элементов интерфейса и иконок-носителей смысла 3:1.

| Пара | Коэффициент | Результат | Где используется |
|---|---|---|---|
| `ink` на `surface` | 20.26 | AA текст | основной текст |
| `ink` на `brand-100` | 17.20 | AA текст | плашки |
| белый на `ink` | 20.26 | AA текст | `.btn-primary` |
| белый на `ink` hover `#383838` | 11.73 | AA текст | hover `.btn-primary` |
| `muted` на `surface` | 6.01 | AA текст | описания, подписи |
| `muted` на `page` | 5.76 | AA текст | описания на фоне страницы |
| `teal` на `ink` | 7.78 | AA текст | не используется, для справки |
| `brand-700` на `brand-50` | 3.93 | только крупный текст и UI 3:1 | hover ссылок на плашках |
| `brand-700` на `surface` | 4.22 | только крупный текст и UI 3:1 | hover ссылок |
| `teal-dark` на `surface` | 3.43 | только крупный текст и UI 3:1 | не используется для текста |
| **белый на `teal`** | **2.60** | **не проходит** | `.btn-accent`, `.badge-teal`, `.about-hero__eyebrow`, `.excursion-parus-photos__more` |
| **`teal` на `surface`** | **2.60** | **не проходит** | `text-teal` в `.journal-card__more`, `.about-note__label`, `.excursion-parus-link`, иконки-признаки в карточке (галочка «Перевірено», глобус) |
| **`muted-light` на `surface`** | **2.92** | **не проходит** | placeholder, `.journal-card__date`; допустим только для декора |
| **`muted-light` на `page`** | **2.80** | **не проходит** | то же на фоне страницы |
| **`brand-500` на `surface`** | **2.81** | **не проходит** | `text-brand-600` в `.article-byline-panel__cta`, фокусная рамка `.input` (3:1 для UI не выполнено) |
| **белый на `brand-500`** | **2.81** | **не проходит** | нигде не используется, не применять |
| **рамка `border` `#dddddd` на `surface`** | **1.36** | **не проходит 3:1** | рамки полей, `.btn-secondary`; текст внутри читается, но граница слабая |

Как пользоваться:

- для текста на белом и `page` брать `ink` или `muted`;
- кнопки с текстом брать `.btn-primary` (`ink`) или `.btn-secondary`; `.btn-accent` (белый на teal, 2.60:1) для текста не использовать, пока не решено, каким тоном его заменить;
- `teal` и `brand-500` только как декор, рамка или иконка рядом с текстом, который сам проходит;
- `muted-light` не использовать для смысла: placeholder и дата выводятся как вспомогательный текст.

Открыто, решает разработчик: чем заменить белый на teal в `.btn-accent`, `.badge-teal`, `.journal-card__more` и значке группы на карте (`.gaido-cluster`), и нужна ли более плотная рамка у `.input`. Эти классы общие с другими разделами. Новых цветов здесь не вводится.

## Что учесть сверх таблиц карты

- Карта и CSS по токенам не расходятся: палитра, радиусы 12 / 24 / 28 / 6px и тени `0 2px 10px .04`, `0 12px 32px .08` со сдвигом −2px совпадают. Карта прямо говорит, что белый на teal и `muted-light` на белом не проходят AA, и велит брать для главных кнопок `.btn-primary`, а для мелкого текста `text-muted`.
- `.section-title` и `.section-title-sm` используют вес 600, которого нет в `@font-face` (только 500 и 700).

## Проверено на шаге 1.7

- Фокус с клавиатуры виден в каталоге, на странице бизнеса и в кабинете; у `.input` это рамка `brand-500` (2.81:1, чуть ниже 3:1) и кольцо `brand-50`.
- Галочка «Перевірено» и значок «Онлайн» стоят рядом с подписью, поэтому цвет teal у них декоративный.
