# Дорожная карта: каталог, вакансии и форум в /servis/

Единый источник контекста для всех сессий. Каждый шаг выполняется в новой сессии на указанной модели. Прочитайте файл целиком, выполните **только свой шаг**, затем обновите таблицу статусов и журнал.

## Статус

| Шаг | Что делаем | Сложность | Модель | Статус |
|---|---|---|---|---|
| **1.1** | Миграция категорий, фото бизнеса, сид категорий | Средняя | Sonnet 5.6 | ✅ |
| **1.2** | API каталога, отправка бизнеса, Turnstile, проверка владельца | Высокая | Opus 5.6 | ✅ |
| **1.3** | SEO каталога: meta, JSON-LD, sitemap | Средняя | Sonnet 5.6 | ✅ |
| **1.4** | Страница каталога, фильтры, карточки, карта | Высокая | Opus 5.6 | ✅ |
| **1.5** | Форма добавления, страница бизнеса, кабинет | Средняя | Sonnet 5.6 | ✅ |
| **1.6** | 8 демо-бизнесов и описание дизайн-токенов | Низкая | Haiku 5.5 | ✅ |
| **1.7** | Проверка этапа 1 и исправления | Средняя | Sonnet 5.6 | ✅ |
| ⏸ | **Проверка и коммит разработчиком** | | | ✅ |
| **2.1** | Вакансии: миграция, API, сроки и напоминания | Высокая | Opus 5.6 | ✅ |
| **2.2** | Вакансии: кабинет, список, страница, бейдж и фильтр | Средняя | Sonnet 5.6 | ✅ |
| **2.3** | Вакансии: SEO, демо-данные, проверка этапа 2 | Средняя | Sonnet 5.6 | ✅ |
| ⏸ | **Проверка и коммит разработчиком** | | | ✅ |
| **3.1** | Форум: миграция, API, лимиты, жалобы, архив | Высокая | Opus 5.6 | ✅ |
| **3.2** | Форум: модерация в админке | Средняя | Sonnet 5.6 | ✅ |
| **3.3** | Форум: страницы, форма, «Мої оголошення» | Средняя | Sonnet 5.6 | ✅ |
| **3.4** | Форум: 6 демо-объявлений | Низкая | Haiku 5.5 | ✅ |
| **3.5** | Форум: SEO, полная регрессия всех этапов | Высокая | Opus 5.6 | ✅ |
| ⏸ | **Финальная проверка и коммит разработчиком** | | | ⬜ |

⬜ не начат · 🔄 в работе · ✅ готов · ⚠️ есть проблема (описать в журнале)

ID моделей: `claude-opus-5-6`, `claude-sonnet-5-6`, `claude-haiku-5-5`.

## Правила для каждой сессии

1. Сначала прочитать `AGENTS.md` и этот файл, затем `git status` и `git diff --stat`: изменения прошлых шагов лежат в рабочей папке незакоммиченными. Их не откатывать.
2. Поставить своему шагу 🔄, в конце ✅ или ⚠️ и дописать журнал: что сделано, изменённые файлы, форматы API, отклонения от плана, что осталось.
3. **Не делать коммитов, не переключать ветку, не создавать worktree.** Шаги идут строго по одному в общей папке.
4. Общение на русском, все тексты интерфейса на украинском, обращение на «ви», апостроф `ʼ`.
5. Не читать `.env` и секреты; имена переменных брать из конфига и примеров. Не обращаться к серверам prod и staging, работать только с локальной БД.
6. Не заходить в папки, запрещённые в `AGENTS.md`.
7. Перед завершением собрать затронутую часть: `cd backend && go build ./... && go vet ./... && go test ./...`; TypeScript check и lint для фронтенда.
8. Следующий шаг самостоятельно не начинать.

## Принятые решения

- Стек: Go (chi, pgx, goose) и Next.js/React. Интерфейс раздела — `packages/discover`, обёртка — `apps/web`.
- **Карточка каталога = бизнес** (`providers`). Категории берутся из `service_offerings`. Старые `/api/v1/discover*` сохраняют формат ответа.
- **Бизнес виден сразу после отправки** со статусом `moderation`. Модератор ставит `verified` — это бейдж «Перевірено». Бейдж и фильтр оба смотрят на `status = 'verified'`, а не на `has_verified_docs`. Повторная отправка не снимает `blocked`; `verified` при правке сохраняется.
- Один аккаунт = один бизнес (`providers.user_id` уникален). Публикация требует входа.
- URL без слеша в конце: `/servis/beauty`, `/servis/beauty/berlin`. Слеш есть только у корня раздела, остальное редиректит `apps/web/middleware.ts`.
- Slug существующих категорий не меняются. Зарезервированы: `provider`, `vakansii`, `forum`, `account`, `admin`, `moderator`, `login`, `register`, `forgot-password`, `reset-password`, `legal`, `discover`, `guides`, `guide`, `search`, `map`, `journal`, `excursion`, `downloads`, `deploy`, `katalog`. Полный список в коде — `domain.ReservedServiceSlugs`; там же slug групп категорий проверяются тестом.
- Контакты в открытых ответах не отдаются, только `contact_channels`. Значения выдаёт `POST /contacts/reveal` (`handlers/contacts.go`, `useRevealContacts`). Ссылки допускаются только `http(s)`.
- Антиспам: Cloudflare Turnstile, вход, лимиты. Без ключей проверка пропускается; если это prod — предупреждение в логе.
- Пустые пары категория+город: `noindex` и вне sitemap.

## Дизайн-токены

Источник: `packages/discover/src/styles/theme.css`. Новых цветов и шрифтов не вводить, визуал ucranianos.es не копировать.

| Группа | Значения |
|---|---|
| Текст | ink `#060606`, muted `#636363`, muted-light `#979797` |
| Фон | page `#fafafa`, surface `#ffffff`, sand-100/divider `#f5f5f5`, border `#dddddd` |
| Акценты | teal `#2cb2ab` / `#239a94`; brand `#fb7036` / `#c95a2b`; tint `#fff5f0`, `#ffe8dc` |
| Шрифты | MTS Extended 500/700 uppercase — заголовки; Rubik 16px/1.45 — текст |
| Радиусы | 12px кнопки и поля, 24px `.card`, 28px карточки каталога, 6px бейджи |
| Тени | `0 2px 10px /.04`; hover `0 12px 32px /.08` и сдвиг −2px |
| Кнопки | `.btn-primary`, `.btn-accent`, `.btn-secondary`, `.btn-ghost`, min-height 40px |

Белый на teal и muted-light на белом не проходят AA: главные кнопки `.btn-primary`, мелкий текст `text-muted`, teal декоративный. Mobile-first, видимый focus, alt, lazy-load.

---

## Этап 1. Каталог

### 1.1 Миграция и сид категорий

Файлы: `backend/migrations/000101_service_catalog.sql` (Up и Down), `backend/internal/seed/service_catalog.go`.

Порядок и названия категорий:

| № | slug | Название | № | slug | Название |
|---|---|---|---|---|---|
| 1 | `beauty` | Краса та догляд | 15 | `leisure` ＊ | Дозвілля та розваги |
| 2 | `health` | Здоровʼя та медицина | 16 | `photo-video` | Фото та відео |
| 3 | `legal` | Юридичні послуги | 17 | `celebrations` | Івенти та свята |
| 4 | `accounting` ＊ | Бухгалтерія та податки | 18 | `it` | IT та діджитал |
| 5 | `real-estate` ＊ | Нерухомість | 19 | `finance` ＊ | Фінанси та страхування |
| 6 | `education` | Освіта та курси | 20 | `sport` | Спорт та фітнес |
| 7 | `kids` ＊ | Послуги для дітей | 21 | `transport-taxi` | Таксі та транспорт |
| 8 | `translation` | Переклади | 22 | `tourism` | Подорожі |
| 9 | `auto` | Авто та перевезення | 23 | `cleaning` | Клінінг |
| 10 | `home-repair` | Ремонт та будівництво | 24 | `garden` | Сад/город |
| 11 | `tech-repair` | Ремонт техніки | 25 | `pets` | Домашні улюбленці |
| 12 | `ukrainian-food` | Їжа та кондитерка | 26 | `help-ukrainians` | Допомога українцям |
| 13 | `restaurants` ＊ | Ресторани й кафе | 27 | `ukrainian-places` | Українські місця |
| 14 | `shops` | Магазини та продукти | 28 | `other` ＊ | Інше |

＊ — новая категория; каждой нужна хотя бы одна услуга в `services`.

- `tech` → `tech-repair`; услуга `it-services` и её объявления → `it`. Услуги `restaurant` и `cafe` с объявлениями → `restaurants`. Учесть `UNIQUE(category_id, slug)`.
- Отключить `tech` и `jobs` (`is_active = false`), не удалять. Ни одно объявление не должно остаться в отключённой категории: объявления из `jobs` → `other`.
- Таблица `provider_photos`: `id`, `provider_id` (CASCADE), `storage_key`, `sort_order`, `created_at`, индекс по `provider_id, sort_order`.
- Сид привести к тому же составу. Он не должен снова включать `tech` и `jobs`. Обновить ссылки на старые категории в `seed/demo_platform.go` и `sectionCategorySlugs` (`places` включает `restaurants`).

**Готово, когда:** Up → Down → Up проходит на локальной БД, число объявлений не изменилось, сид повторяем.

### 1.2 API каталога

Новые `repo/postgres/business_repo.go`, `handlers/businesses.go`; правки `provider_repo.go`, `provider_account.go`, `router.go`, конфиг.

- `GET /api/v1/businesses`: `category`, `city` (slug) или `city_id`, `region_id`, `q`, `verified=1`, `online=1`, `jobs=1`, `sort=recommended|new|nearest`, `lat`, `lng`, `radius_km`, `limit` (24, максимум 60), `offset`. Ответ `{items, total}`. Одна строка на бизнес, `LIMIT/OFFSET` и стабильная сортировка в SQL.
- Элемент: `id`, `slug`, `name`, `description`, `cover_url`, `category{slug,name}`, `city_name`, `city_slug`, `is_verified`, `is_online`, `jobs_count`, `distance_km`, `rating_avg`, `rating_count`, `contact_channels`.
- Видны только бизнесы `verified|moderation` с опубликованной услугой в активной категории. `jobs_count` считает `jobs.status='published'`; срок добавит шаг 2.1.
- «Рекомендовані»: сначала проверенные, затем рейтинг, наличие фото и описания, дата.
- `GET /api/v1/businesses/map-points` с теми же фильтрами. Приватность адреса — через существующую `publicCoords`.
- `GET /api/v1/categories`: добавить `count` (видимые бизнесы).
- `POST /api/v1/account/provider/submit`: название, категория, город, описание, контакты, соцсети, формат, до 8 фото, `turnstile_token`. Одна транзакция; создаёт или обновляет профиль и основную услугу, выдаёт `ROLE_PROVIDER`, учитывает `rejectIfRoleRevoked` и slug-алиасы. Пустое поле очищает значение.
- `POST /api/v1/account/provider/media`: загрузка по образцу `UploadOrganizerMedia`, доступна до получения роли, с `UserRateLimit`.
- Публичный профиль и кабинет дополнить `photos`, категорией, городом.
- Turnstile отдельным переиспользуемым сервисом: `TURNSTILE_SECRET_KEY`, для фронтенда `NEXT_PUBLIC_TURNSTILE_SITE_KEY`. Обновить примеры env и сборку Docker, если она передаёт `NEXT_PUBLIC_*`.
- Исправить: `LinkOfferingPoint` и обновление в `UpsertZone` не проверяют владельца.

**Готово, когда:** тесты покрывают фильтры, пагинацию, видимость статусов, чужого владельца, `blocked`, отказ Turnstile. Формат ответов записан в журнал.

### 1.3 SEO

Файлы: `spa_section_meta.go` (`resolveServicesMeta`), `spa_jsonld_builders.go`, `seo_copy.go`, `seo.go`, тесты рядом.

- H1 корня «Українські бізнеси та послуги». Уникальные title, description, H1 и вводный текст каждой категории; для пары с городом падеж через `ukInLocative`.
- Ссылки категорий ведут на свои адреса (сейчас все на `/`). `BreadcrumbList`, `ItemList`; FAQ и `FAQPage` на корне; `LocalBusiness` на странице бизнеса. Рейтинг в разметку только при наличии отзывов, скрытые контакты не раскрывать.
- FAQ: як потрапити в каталог, чи безкоштовно, як працює «Перевірено», як розмістити вакансію.
- Категории, непустые пары с городом и бизнесы в sitemap. Неизвестный slug → `found: false`.
- Проверить `middleware.ts`: старые `?category=` → 301 на новый адрес.

### 1.4 Страница каталога

`CatalogPage` вместо `DiscoverPage`; маршруты `/`, `/:category`, `/:category/:city` после статических. Компоненты: `CategoryGrid`, `CatalogFilters`, `BusinessCard`, `AddBusinessCta`, `CatalogFaq`, `EmptyState`. Типы и методы в `packages/api-client`.

1. Hero: H1 «Українські бізнеси та послуги», подзаголовок «Знайдіть україномовних спеціалістів і сервіси поруч з вами», выбор места и поиск. На категориях компактный заголовок и крошки.
2. Сетка категорий: иконка, название, количество.
3. Фильтры: категория, город, «Перевірені», «Онлайн», сортировка «Рекомендовані / Нові / Поруч зі мною», счётчик, сброс. «Є вакансії» добавит шаг 2.2. Состояние хранится в URL.
4. Карточки 1/2/4 колонки: фото, название, категория, город, 2 строки описания, бейджи, «Детальніше», «Написати» с иконками каналов (раскрытие по клику).
5. «Показати ще» через `useInfiniteQuery`.
6. «Тут можете бути ви» → «Додати себе в каталог» (`/account/provider`).
7. Карта загружается по кнопке: «Мапа на весь екран / Сховати мапу».
8. SEO-текст и FAQ.
9. Пусто: «Поки що тут немає закладів — додайте перший».

Результаты видны без выбора города. Геолокация запрашивается только по клику. Сохранённый в `LocationContext` город не должен незаметно фильтровать каталог. Переиспользовать `HomeHero`, `LocationPicker`, `DiscoverMap`, `Breadcrumbs`, `useRevealContacts`, `Seo`.

### 1.5 Форма и страница бизнеса

- `BusinessForm` в `/account/provider`: назва, категорія, місто (`GeoCityPicker`), опис, контакти, соцмережі, фото, онлайн. Компонент Turnstile переиспользуемый. Понятные ошибки, статус и ссылка на карточку. Гость после входа возвращается к форме.
- Точки на карте (`PointLocationForm`) и дополнительные услуги сохранить.
- `ProviderPage`: галерея, бейджи, описание, услуги, адреса, контакты, крошки; место под вкладку «Вакансії». Убрать ссылку на `/discover`.
- В нынешнем `ProviderOfferingForm` ошибка: при сохранении услуги отправляется `website_slug`, который API игнорирует.
- Проверить, не блокирует ли CSP в `deploy/nginx/tourister.conf` адрес `challenges.cloudflare.com`.

### 1.6 Демо-данные и токены

- `backend/internal/seed/demo_services.go`, флаги `cmd/seed -services`, `-services-reset`, `-services-clean` и цели Makefile по образцу демо-туров. 8 бизнесов: разные категории и города, есть онлайн, проверенные и без фото. Реальные компании и люди не используются.
- Очистка удаляет только демо-записи.
- `docs/DESIGN-TOKENS.md`: токены с назначением и классами.

### 1.7 Проверка этапа 1

- Go: build, vet, test. Фронтенд: типы, lint, test, `npm run build -w @gaido/web`.
- Браузер, 375/768/1440px: фильтры, «Показати ще», карта, пустое состояние, клавиатура, focus.
- Путь: вход → форма → каталог → модератор ставит «Перевірено» → бейдж.
- Регрессия `/svit/`, `/vezu/`, вход, кабинеты гида и перевозчика; `scripts/seo-check.sh` против локального адреса.
- Найденные ошибки исправить, итог и команды проверки для разработчика — в журнал.

## Этап 2. Вакансии

### 2.1 Бэкенд

- `000102_jobs_cabinet.sql`: в `jobs` добавить `category_id`, `work_format` (`office|remote|hybrid`), `published_at`, `expires_at`, `reminded_at`. Срок старых записей считать от момента миграции.
- CRUD, закрытие и продление на 30 дней в `/account/provider/jobs`, только для владельца. Публичные `GET /jobs` (категория, город, `provider`, пагинация) и `GET /jobs/{id}`: только активные вакансии видимых бизнесов.
- `contacts/reveal` с типом `job`; контакты убрать из открытых ответов.
- `jobs_count` и `jobs=1` в каталоге учитывают срок.
- Цикл рядом с `startExpirationLoop` в `internal/app/app.go`: за 3 дня уведомление и письмо, по истечении `archived`. Напоминание ровно одно на срок, даже при сбое почты. Механизм пригодится шагу 3.1.

### 2.2 Интерфейс

- Кабинет: список и форма (посада, опис, вимоги, умови, графік, мова, оплата за бажанням, місто/формат, контакт, термін), закрыть, продлить.
- Вкладка «Вакансії» на странице бизнеса, «Відгукнутися» через раскрытие контакта.
- `/servis/vakansii` с фильтрами по категории и городу; `/servis/vakansii/<slug>-<id>`.
- Бейдж «Є вакансії» с числом, фильтр, ссылка «Вакансії» в `DiscoverHeader`, ответ в FAQ.

### 2.3 SEO, данные, проверка

- `JobPosting` только на странице отдельной вакансии (`datePosted`, `validThrough`, `hiringOrganization`, `jobLocation` или `TELECOMMUTE`), не на списке. Просроченные — вне sitemap и без разметки.
- Вакансии двум демо-бизнесам. Проверки как в 1.7, включая истечение срока.

## Этап 3. Форум «Шукаю / Дарую / Продам»

### 3.1 Бэкенд

- `000103_classifieds.sql`: `classifieds` (`rubric`: `seek|give|sell`), `classified_photos` (до 5), `classified_recommendations` (один голос на аккаунт). Не смешивать с `/svit/forums` и `forum_topics`.
- Категории: дитячі товари, одяг, меблі, техніка, авто, житло, послуги, речі для дому, інше.
- Статусы `pending → published|rejected → archived`; правка опубликованного возвращает `pending`. Архив через 30 дней от публикации, напоминание за 3 дня, продление.
- Не более 3 объявлений за 24 часа, счёт в БД и устойчив к параллельным запросам. Turnstile, `UserRateLimit`.
- Цена обязательна только для `sell`. API: список, страница, CRUD автора, рекомендация, действия модератора.
- `POST /complaints`: таблица и админка есть, а приёма жалоб нет. Проверять цель, не допускать дублей. `contacts/reveal` с типом `classified`.

### 3.2 Модерация

`packages/portal/src/pages/AdminPages.tsx` и `AdminEntityLists.tsx`: вкладка «Форум» для админа и модератора, фильтр статуса, публикация, отклонение с причиной. В «Скарги» показать объявление ссылкой. Действия пишутся в аудит, автор получает уведомление.

### 3.3 Страницы

- `/servis/forum`; рубрики `/forum/shukaiu`, `/forum/daruiu`, `/forum/prodam`; объявление `/forum/ogoloshennia/<slug>-<id>`; форма, «Мої оголошення», правила и запрещённые темы.
- Фильтры по категории и городу. Карточка: фото, заголовок, цена, город, дата, автор, «Рекомендую», «Написати», «Поскаржитись». Для «Дарую» — «Безкоштовно».
- Пусто: «Поки що тут порожньо — додайте перше оголошення».
- Блок форума на каталоге и ссылка «Форум» в `DiscoverHeader`.

### 3.4 Демо-объявления

6 объявлений, по 2 на рубрику, в `demo_services.go` с очисткой.

### 3.5 SEO и финальная проверка

- Meta, крошки, sitemap и `noindex` для форума; неопубликованные объявления не раскрываются.
- Все проверки из 1.7 по трём этапам, права доступа ко всем новым маршрутам, Up/Down/Up трёх миграций.
- Итог в журнал: что готово, что проверено, что нужно для выкладки (миграции, ключи Turnstile).

---

## Нужно от разработчика

- Ключи Cloudflare Turnstile для staging и prod до выкладки этапа 1.
- Демо-бизнесы для каталога (шаг 1.6), в рабочей БД локально один раз: `make seed-services`. Сброс: `make seed-services-reset`, очистка: `make seed-services-clean`. Нужен `APP_ENV=development` в вашем `.env`, иначе команда откажется работать.
- Проверка и коммит на каждой паузе ⏸.

## Журнал

Формат записи: `### Шаг N — дата, модель`, затем «Сделано», «Файлы», «Контракты/решения», «Проверено», «Осталось».

### Подготовка — 2026-12-26, Opus 5.6

- Сделано: изучен код, утверждён план, создан этот файл. Код проекта не изменён.

### Шаг 1.1 — 2026-12-26, Sonnet 5.6

**Сделано**
- 28 категорий по таблице, `tech` и `jobs` отключены, услуги и объявления перенесены, создана таблица `provider_photos` с индексом `(provider_id, sort_order)`.
- Сид приведён к тому же составу, `tech` и `jobs` из него убраны. `places` включает `restaurants`.

**Файлы**
- `backend/migrations/000101_service_catalog.sql` (новый)
- `backend/internal/seed/service_catalog.go`, `backend/internal/seed/demo_platform.go`
- `backend/internal/repo/postgres/provider_repo.go` (`sectionCategorySlugs`)

**Контракты и решения**
- Номер 000101, а не 000099: версии 99 и 100 заняты Go-миграциями в `backend/internal/dbmigrate`. Следующие свободные: 000102 (вакансии), 000103 (форум), в разделах 2.1 и 3.1 номера исправлены.
- Перед выбором номера новой миграции смотреть и `migrations/`, и `internal/dbmigrate/`.
- Down восстанавливает прежнее состояние по служебным таблицам `catalog_000101_*` (Up их создаёт, Down удаляет). Новая категория при Down остаётся, если в ней уже появились объявления или предложения услуг.
- Услуги `tech` переехали в `tech-repair` (id сохранены), `it-services` в `it`, `restaurant` и `cafe` в `restaurants`. Объявления из `jobs` получают категорию и услугу `other`.
- У новых категорий по одной услуге с тем же slug; у `restaurants` это `restaurant` и `cafe`.
- `provider_photos.storage_key`: шагу 1.2 учесть эти файлы при удалении и очистке медиа.

**Проверено**
- Локальная БД: Up → Down → Up. Объявлений 23 до и после каждого этапа, вакансий 7, заявок 5, предложений 1; в отключённых категориях 0; после Down категории, услуги, объявления и предложения совпали с исходными.
- На копии с тестовыми объявлениями в `jobs`, `it-services` и без услуги: перенос и откат верны.
- `cmd/seed -reference` дважды подряд: результат одинаковый, `tech` и `jobs` не включаются.
- `go build ./...`, `go vet ./...` проходят.

**Проблемы, не связанные с шагом (не исправлялись)**
- `go test ./...`: падают `TestSmoke_contactPaywall`, `TestSmoke_excursionCRUD`, `TestSmoke_adminImpersonateGuide` в `internal/app`. Так же падают на неизменённом `HEAD` с базой из бэкапа. Остальные пакеты проходят.
- На пустой БД `cmd/seed` падает с `no rows in result set`: `ensureGeo` ищет города `moscow` и `spb`, и до каталога услуг сид не доходит.
- Smoke-тесты пишут прямо в локальную БД (после прогонов в ней добавились тестовые пользователи).

**Осталось**
- Локальная БД оставлена на версии 101. Заодно на ней применилась ранее не выполненная `000100_guide_public_names_fix`.

### Шаг 1.2 — 2026-12-26, Opus 5.6

**Сделано**
- Каталог бизнесов с фильтрами, сортировкой и страницами в SQL, точки карты, `count` в категориях.
- Отправка бизнеса одной транзакцией, загрузка фото до получения роли, сервис Turnstile.
- `LinkOfferingPoint` и `UpsertZone` проверяют владельца. Чужая услуга, точка или зона → 404. Нельзя и создать зону на чужую услугу.

**Файлы**
- Новые в `backend/internal/`: `repo/postgres/business_repo.go`, `http/handlers/businesses.go`, `domain/business.go`, `service/turnstile/turnstile.go`; тесты `app/businesses_test.go`, `http/handlers/businesses_test.go`, `repo/postgres/business_repo_test.go`, `service/turnstile/turnstile_test.go`.
- Изменены там же: `repo/postgres/provider_repo.go`, `repo/postgres/profile_slug_alias_repo.go` (резерв адреса внутри чужой транзакции), `http/handlers/{provider_account,discover,handlers}.go`, `http/router.go`, `app/app.go`, `config/config.go`, `seed/demo_platform.go` (новая сигнатура `LinkOfferingPoint`).
- `.env.example`, `deploy/env.production.example`, `deploy/env.staging.example`, `docker-compose.yml`. `rbac/policy.csv` не менялся: маршруты `/account/provider/*` там уже разрешены.

**Контракты: `GET /api/v1/businesses`** (без входа)
- Параметры: `category`, `city` (slug) или `city_id`, `region_id`, `q` (до 100 символов), `verified=1`, `online=1`, `jobs=1`, `sort=recommended|new|nearest`, `lat`, `lng`, `radius_km` (до 500), `limit` (24, максимум 60), `offset`. Неверные значения игнорируются, неизвестная категория или город дают пустой список.
- `{"items":[…],"total":11}`, элемент:
  ```json
  {"id":4,"slug":"olena-beauty","name":"Olena Beauty","description":"…","cover_url":"<public_key>",
   "category":{"slug":"beauty","name":"Краса та догляд"},"city_name":"Берлін","city_slug":"berlin",
   "is_verified":true,"is_online":false,"jobs_count":0,"distance_km":0.5,
   "rating_avg":4.6,"rating_count":12,"contact_channels":["phone","telegram"]}
  ```
- `cover_url`: ключ первого фото, иначе `avatar_url`, иначе `""`; выводить через `resolveMediaUrl`. `description` обрезан до 300 символов. `distance_km` равен `null`, если нет точки отсчёта.
- `category` — та, по которой бизнес найден; без фильтра — его первая опубликованная услуга.
- Город: основной город, активная точка или зона обслуживания. Онлайн-бизнесы из других городов в выдачу города не попадают.
- `sort=nearest` считает от `lat/lng`, без них от центра города, без города работает как `recommended`. `radius_km` с `lat/lng` сужает выдачу; с одним городом расширяет её на окрестности.
- `contact_channels` пуст, если контакты закрыты платным размещением (`/contacts/reveal` их тоже не выдаст). Раскрытие: `POST /contacts/reveal` `{"type":"provider","id":<id>}`.

**Контракты: `GET /api/v1/businesses/map-points`**
- Те же фильтры, без страниц, до 2000 точек: `{"items":[{"point_id":2,"business_id":4,"slug":"…","name":"…","category":{…},"label":"Mitte","city_name":"Берлін","city_slug":"berlin","is_verified":true,"lat":52.522,"lng":13.407,"precision":"approximate"}]}`.
- `precision`: `exact` — точный адрес; `approximate` — сдвиг около 200 м, вместо подписи район или город; `city` — адрес скрыт или не указан, центр города (`point_id=0`, если точки нет). В центре города маркеры совпадают, интерфейсу нужна группировка.

**Контракты: `GET /api/v1/categories`**: у каждой категории `count` — число видимых бизнесов.

**Контракты: `POST /api/v1/account/provider/submit`** (вход, 5 в минуту и 30 в час)
- Тело: `{"name","category":"<slug>","city_id":1,"description","phone","email","telegram","whatsapp","viber","instagram","facebook","website","formats":["on_site","mobile","online"],"photos":["<public_key>"],"turnstile_token"}`.
- **Форма заменяет данные целиком:** пустое или пропущенное поле очищает значение, в том числе фото и контакты. Перед правкой заполнить её из кабинета.
- Обязательны название (2–120), категория, хотя бы один контакт и город; город не нужен, если есть `online`. Пустой `formats` = `on_site`. До 8 фото, порядок сохраняется.
- Ответ 201 (создан) или 200 (обновлён): `{"id","slug","status":"moderation|verified","offering_id","offering_status","is_visible"}`.
- Ошибки: 400 `VALIDATION_ERROR` с `error.details.fields[{field,message}]` (поле `contacts`, если нет ни одного контакта); 400 `TURNSTILE_FAILED`; 503 `TURNSTILE_UNAVAILABLE`; 403 `PROVIDER_BLOCKED`; 403 `ROLE_REVOKED`; 409 `SLUG_TAKEN`; 429 `RATE_LIMITED`. Токен одноразовый: после любой ошибки виджет обновить.

**Контракты: `POST /api/v1/account/provider/media`** (вход, 30 в минуту): multipart `file`, необязательно `original`. Ответ 201 `{"public_key":"….jpg"}`. PDF отклоняется.

**Контракты: профиль и кабинет**
- `GET /providers/{slug}`: добавлены `photos` (ключи), `category{slug,name}|null`, `city_id`, `city_name`, `city_slug`, `formats`, `is_verified`.
- `GET /account/provider`: на верхнем уровне те же поля без `is_verified`, а также `main_offering_id`, `is_visible`.

**Контракты: Turnstile**: `h.verifyTurnstile(w, r, token)` подходит для форума. `TURNSTILE_SECRET_KEY` читает API, `NEXT_PUBLIC_TURNSTILE_SITE_KEY` встраивается при сборке фронтенда; скрипты деплоя берут оба из env-файла. Если Cloudflare недоступен, отправка отклоняется.

**Решения и отклонения**
- `name` = `display_name`; `business_name` форма не трогает: им пользуется и кабинет перевозчика. **Контакты у бизнеса и перевозчика общие** (`providers`), их очистка в форме видна и в `/vezu/`.
- Основная услуга — самая ранняя неотклонённая. Свои название и описание услуги форма не перезаписывает. При смене категории `service_id` сбрасывается.
- Отклонённую модератором услугу повторная отправка не публикует: `is_visible=false`.
- Бизнесы удалённых аккаунтов в каталог не попадают.
- Расстояние считается от публичных координат, чтобы по нему нельзя было вычислить скрытый адрес.
- `PUT /account/provider/profile` теперь принимает в `website` только `http(s)`; адрес без схемы дополняется `https://`.
- Для шага 2.1: условие активной вакансии — константа `businessActiveJobSQL`, в неё добавить срок.

**Проверено**
- `go build ./...` и `go vet ./...` проходят. Все пакеты, кроме `internal/app`, проходят `go test`.
- `internal/app`: 9 новых тестов проходят (фильтры и сортировка, страницы, видимость статусов, карта и скрытые адреса, отправка, `blocked`, снятая роль, параллельная отправка, Turnstile, чужой владелец, прежний набор полей `/discover*`). Записи этих тестов удаляются из БД.
- Сравнение с прогоном до правок: падают те же три теста на тех же строках с теми же ошибками — `TestSmoke_contactPaywall` (`:368`, 200 вместо 404), `TestSmoke_excursionCRUD` (`:640`, город не найден), `TestSmoke_adminImpersonateGuide` (`:846`, логин другого вида). Новых падений нет, с каталогом причины не связаны: статус гида, город в базе, генерация логина.
- На демо-данных локальной БД: 11 бизнесов, ответы за 3–80 мс.

**Осталось**
- Проверка с настоящими ключами Turnstile: тесты используют подставной сервер.
- Файлы удалённых из профиля фото остаются в хранилище, как и у других разделов.

**Дополнение: скрытые адреса в старых ответах** (по просьбе разработчика)
- `GET /providers/{slug}`, `/discover` и `/discover/map-points` раскрывали координаты и адрес скрытых точек. Теперь правило одно для всех открытых ответов, функция `publicPoint` в `provider_repo.go`:
  - `exact` — без изменений;
  - `district`, `approximate` — координаты со сдвигом, `address_text` пуст, вместо подписи район или город;
  - `hidden` — центр города, без района и адреса; если координаты города неизвестны, точка не отдаётся.
- Поиск по радиусу и `distance_km` в `/discover` считаются от тех же публичных координат (`publicPointLocationSQL`).
- Набор полей не изменился. В `/discover` у неточных точек `point_label` пуст. Владелец видит свои точки полностью.
- Прежняя `publicCoords` заменена на `publicPoint`; для новых открытых ответов брать `ListPublicPointsByProvider`, а не `ListPointsByProvider`.
- Тест: `TestPublicPoints_hideAddress`. После правки build, vet и остальные тесты повторены: падают те же три smoke-теста с теми же ошибками.
- Ограничение: сдвиг для `district` и `approximate` постоянный (0.002°), поэтому это не строгая защита. Для настоящей приватности автор выбирает `hidden`.

### Шаг 1.3 — 2026-12-26, Sonnet 5.6

**Сделано**
- Свои title, description, H1 и вводный текст у корня, 28 категорий и пар «категория + город». Пустая пара — `noindex`; неизвестные категория или город, `tech`, `jobs` — `found: false`.
- `BreadcrumbList` и `ItemList` на корне, категории и паре; `FAQPage` на корне; `LocalBusiness` на странице бизнеса (без контактов; улица и координаты только для точной адреса; рейтинг только при отзывах).
- Страница бизнеса, которого нет в каталоге (нет опубликованной услуги, аккаунт удалён), открывается с `noindex` без разметки; `blocked` — `found: false`.
- Sitemap: активные категории, непустые пары, видимые бизнесы.
- `/servis/?category=<slug>` → 301 на `/servis/<slug>`, остальные параметры сохраняются.
- robots.txt: `Disallow: /servis/account` закрывал по префиксу и `/servis/accounting`; правило заменено на три точных.
- `appendJsonLd` больше не выводит блок `null` для пустого списка (касалось и других разделов).

**Файлы**
- `backend/internal/http/handlers/`: `spa_section_meta.go`, `seo_copy.go`, `seo.go`, `spa_jsonld_builders.go`, `spa_jsonld_test.go`
- `backend/internal/repo/postgres/business_repo.go` (`IsListed`, `ListSitemapBusinesses`, `ListCategoryCities`), `backend/internal/domain/business.go`
- `backend/internal/app/businesses_seo_test.go` (новый)
- `apps/web/middleware.ts`. `LcpFrame.tsx` не менялся.

**Контракты для шага 1.4**
- **Тексты и FAQ берутся из Go, копий во фронтенде не заводить:** `GET /api/v1/seo/page-meta?path=/servis[/<категория>[/<город>]]&host=<hostname>` → `title`, `description`, `crawl_body.h1`, `crawl_body.paragraphs`, `crawl_body.faq[{question,answer}]` (только корень). `CatalogFaq`, H1 и SEO-текст выводить из этого ответа; `Seo` на клиенте — с теми же title и description, иначе перезапишет серверные.
- В пустой категории или паре последний абзац — «Поки що тут немає закладів — додайте перший.»: не продублировать его с `EmptyState`.
- **Конфликт маршрутов:** `legal` — и категория, и `/legal/:slug` в `packages/discover/src/routes.tsx`. Документы только `privacy`, `site-rules`, `placement-rules`; остальные `/legal/<x>` — это категория + город, а `/legal` — категория. Статический маршрут `legal/:slug` нужно заменить на три явных.
- Ответ «Чи безкоштовно» зависит от настройки `guide_placement_payments_enabled`.
- Для шага 2.2: вопрос про вакансии добавить в `servicesHomeFAQ` (`seo_copy.go`) и поправить ожидаемое число в тесте.

**Проверено**
- `go build ./...`, `go vet ./...` проходят. `go test ./...`: падают только прежние три smoke-теста.
- TypeScript check `apps/web` и oxlint для `middleware.ts` проходят.
- Редиректы проверены вызовом `middleware()` напрямую, циклов нет. В браузере не проверялось.

**Осталось**
- Маршрутов `/servis/<категория>` в SPA пока нет — они появятся в шаге 1.4; до него редирект со старых ссылок ведёт на адрес без клиентской страницы.

### Шаг 1.4 — 2026-12-26, Opus 5.6

**Сделано**
- `CatalogPage` на `/servis/`, `/servis/<категория>`, `/servis/<категория>/<город>` вместо `DiscoverPage`: hero, сетка категорий, поиск, фильтры, карточки 1/2/4, «Показати ще», карта на весь экран, CTA, SEO-текст, FAQ, пустое состояние, ошибка загрузки, страница «не знайдено» с `noindex`.
- Всё состояние в URL: `/<категория>/<город>?q&verified=1&online=1&sort=new|nearest&map=1`; город без категории — `?city=`. «Назад» и перезагрузка сохраняют фильтры.
- Карта: группировка маркеров, совпавшие точки раскладываются веером; Esc и «Назад» закрывают карту, фокус возвращается на кнопку.

**Файлы**
- `packages/discover/src/`: новые `pages/CatalogPage.tsx`, `pages/NotFoundPage.tsx`, `components/catalog/*`, `components/ContactIcon.tsx`, `hooks/useGeoPoint.ts`, `lib/{catalogUrl,contactLinks,plural,leafletCluster}.ts` и тесты; изменены `routes.tsx`, `index.ts`, `LocationPicker`, `DiscoverMap`, `LeafletMap`, `Breadcrumbs`, `LegalDocumentPage`; удалены `DiscoverPage`, `DiscoverOfferingsList`, `OfferingCard`.
- `packages/api-client/src/api/`: новые `businesses.ts`, `seo.ts`, `types/businesses.ts`, `businesses.test.ts`; изменены `client.ts`, `types/discover.ts`.
- `packages/discover/package.json`, `package-lock.json`: `leaflet.markercluster` и типы, `vitest`, скрипт `test`. `DiscoverHeader`, `LcpFrame`, `theme.css` не менялись.

**Решения**
- Старые `?section=`: `transport` → `/transport-taxi`, `help` → `/help-ukrainians`, `places` → `/ukrainian-places` (раньше раздел включал и рестораны с магазинами), неизвестный — корень. `format=online` → `online=1`; `availability` и другие `format` отбрасываются. Перевод идёт на клиенте.
- Город из `LocationContext` только предлагается («Раніше ви обирали»). Координаты округляются до 3 знаков, живут в `sessionStorage`, в URL не попадают.
- Viber показан текстом: ссылки мессенджеров и сайтов только `http(s)`, телефон и email — `tel:`/`mailto:`.
- Фразу о пустом каталоге показывает только `EmptyState`, из SEO-текста она убирается.
- `LeafletMap` общий с `PointLocationForm`: новые `cluster` и `fill` необязательны.

**Проверено**
- Браузер, 375/768/1440px, копия БД с 60 тестовыми бизнесами: маршруты, фильтры, поиск, сортировка, дозагрузка, карта, контакты, отказ и согласие на геолокацию (подменённый ответ браузера), обрыв сети, обход Tab с видимым фокусом. На последней версии ошибок в консоли нет.
- TypeScript check, тесты `discover` (19) и `api-client`, oxlint без ошибок. `next build` прошёл в отдельной копии проекта, без `.env`.

**Осталось**
- **Не запускать второй `next dev` или `next build` в папке проекта при работающем `goproject-web-1`:** контейнер монтирует её целиком, и `apps/web/.next` у них общий. На этом шаге из-за этого 5175 временно отдавал 500.
- `npm run lint` падает: `oxlint` не указан в зависимостях. Проверка шла через `npx oxlint`.
- Исправлено после шага: `seo_page_meta.go` больше не кэширует `found: false`, если клиент оборвал запрос. Расчёт meta не зависит от отмены и ограничен 10 с; при таймауте ответ 503 без кэша. Тесты: `TestServicesSEO_canceledRequestKeepsPage`, `TestGetSpaPageMetaJSON_timeoutIsNotCached`. Быстрая ошибка БД (не таймаут) по-прежнему выглядит как «страницы нет» и живёт в кэше 60 с.
- `useJsonLd` снимает `type` у серверного JSON-LD; при обновлении серверного дерева React пишет в консоль `SyntaxError` (видно при hot reload).
- Description и canonical дублируются (сервер + Helmet) и в других разделах; после переходов внутри SPA остаётся canonical первой страницы.
- `Breadcrumbs` на остальных страницах `/servis` пишет в JSON-LD адреса без `/servis`.
- Редиректы middleware теряют нестандартный порт (`127.0.0.1:5175/servis` → `127.0.0.1/servis/`).

### Шаг 1.5 — 2026-12-26, Sonnet 5.6

**Сделано**
- `/account/provider`: `BusinessForm` (название, категория, формат, город, описание, контакты и соцсети, до 8 фото с выбором обложки, Turnstile), статус и ссылка на карточку. Ошибки у полей, фокус на первой, введённое сохраняется.
- Форма заполняется только свежим ответом кабинета; при ошибке загрузки не показывается. Заблокированному форма не выводится.
- Точки на карте сохранены, добавлен выбор приватности с пояснениями. «Дополнительные услуги» без выбора города: город бизнеса меняет только основная форма (заодно убрана отправка `website_slug`).
- Страница бизнеса: крошки, бейджи, галерея, описание, услуги, адреса, контакты по клику; ссылки на `/discover` нет. Title, description, `noindex` и JSON-LD берутся из `/seo/page-meta`.
- Гость после входа, регистрации по письму или OAuth возвращается к форме (намерение в `localStorage`, 1 час). Исправлено: кабинет передавал в `from` путь с `/servis`, и после входа человек попадал на «Огляд».

**Файлы**
- `packages/discover/src/`: новые `components/provider/{BusinessForm,PhotoField,BusinessGallery,BusinessContacts}.tsx`, `components/ContactList.tsx`, `lib/{businessForm,returnTo}.ts` и тесты; изменены `pages/provider/ProviderAccountPage.tsx`, `pages/ProviderPage.tsx`, `pages/AuthPages.tsx`, `layouts/DiscoverLayout.tsx` (пункт «Мій бізнес»), `components/provider/PointLocationForm.tsx`, `components/catalog/BusinessCard.tsx`.
- `packages/ui-primitives/src/TurnstileWidget.tsx`: для форума `<TurnstileWidget onToken resetKey />` и `turnstileEnabled`.
- `packages/api-client/src/api/`: `discover.ts` (`submitBusiness`, `uploadBusinessPhoto`), `types/{discover,businesses}.ts`.
- `backend/internal/http/handlers/provider_account.go`, `backend/internal/app/businesses_test.go`.

**Контракт (дополнение)**
- `GET /account/provider` без роли автора, но с записью `providers` (перевозчик): `profile: null` и `draft {profile, photos, category, city_id, city_name, city_slug, formats}`. Без этого форма открылась бы пустой и отправка стёрла бы общие контакты.

**Проверено**
- Браузер на копии проекта и БД: гость → регистрация → форма с двумя фото → карточка в каталоге → страница бизнеса; повторное сохранение без потерь; `PROVIDER_BLOCKED`, `ROLE_REVOKED`, `RATE_LIMITED`, `TURNSTILE_FAILED`, `is_visible=false`, ошибка загрузки кабинета, работа с тестовым ключом Turnstile и без ключа; клавиатура; 375, 768 и 1440px. В консоли только ответы намеренно неверных запросов.
- TypeScript check `apps/web`, тесты `discover`, `api-client`, `ui-primitives`, `npx oxlint` (три старых предупреждения), `next build` в копии (первая попытка упала на загрузке Google Fonts, повтор прошёл).
- `go build`, `go vet` проходят; `go test ./...` — прежние три smoke-теста и новый тест шага, в котором была ошибка SQL; после исправления тесты `TestBusinesses*`, `TestProviderAccount*`, `TestServicesSEO*` проходят.
- CSP: ни nginx, ни приложение заголовок `Content-Security-Policy` не задают, `tourister.conf` не менялся.

**Осталось**
- Настоящие ключи Turnstile не проверялись; сообщение «Зачекайте, доки завершиться перевірка» и сбой загрузки скрипта виджета в браузере не проверялись.
- Возврат после OAuth в браузере не проверялся (механизм тот же, что после письма).
- Первый прогон `go test` шёл на рабочей локальной БД: smoke-тесты оставляют в ней тестовых пользователей. Повторные прогоны — на копии.

### Шаг 1.6 — 2026-12-26, Haiku 5.5

**Сделано**
- `backend/internal/seed/demo_services.go`: 8 демо-бизнесов. Флаги `-services`, `-services-reset`, `-services-clean` и цели `seed-services*` в Makefile. Устройство как у демо-туров; запуск только при `APP_ENV=development` или `test`. Туры блокируют только production, здесь строже.
- Состав: beauty / Берлін (verified, точный адрес, 2 фото); health / Варшава (moderation, район, без фото); legal / онлайн без города и адреса (moderation, без фото); accounting / Прага (moderation, адрес скрыт, без фото); auto / Відень (verified, район, 1 фото); tech-repair / Лісабон (verified, точный адрес, без фото); kids / Гамбург (moderation, приблизительная точка, 2 фото); restaurants / Краків (verified, район, 3 фото).
- Итого: verified 4, moderation 4; с фото 4, без фото 4; онлайн 1; адрес exact 2, district 3, approximate 1, hidden 1.
- `docs/DESIGN-TOKENS.md`: токены по `theme.css`, классы, сетка, радиусы, тени, кнопки и таблица контраста WCAG. Найденные расхождения с картой описаны в самом документе.
- Тест `internal/seed/demo_services_test.go`: состав набора без подключения к БД.

**Файлы**
- Новые: `backend/internal/seed/demo_services.go`, `backend/internal/seed/demo_services_test.go`, `docs/DESIGN-TOKENS.md`.
- Изменены: `backend/cmd/seed/main.go` (флаги и гард), `backend/internal/app/app.go` (`RunServicesDemoSeed`, `CleanServicesDemoSeed`), `Makefile` (цели).

**Контракты и решения**
- Учётные записи: логин `biz-demo-<slug>`, e-mail `demo-<slug>@example.com`, пароль `business12345`. Метка в `providers.about`: `#demo-services`.
- Очистка удаляет пользователей с таким логином и e-mail. Провайдеры, услуги, точки и фото удаляются каскадно. Другие пользователи, гиды, перевозчики и туры не затрагиваются.
- Повторный запуск без `-reset` возвращает ошибку и ничего не добавляет.
- Фото: статика сайта `/images/home/*.jpg` из репозитория, ключи с ведущим `/`. Из сети ничего не загружалось. Это не фото бизнесов, галерея проверяется загрузкой в кабинете.
- Рейтинг и отзывы: 0, не выдуманы. Телефоны `+XX 000 000 01XX`, сайт `https://example.com/<slug>`, почта на `example.com`. Соцсети и telegram пусты.
- Адреса вымышлены. Точки смещены от центра города на 0.001–0.003°, это не реальные адреса. `address_text` пишется только для `exact`.
- В API `contact_channels` у всех восьми: phone, email, website.
- Вакансий нет (этап 2).

**Проверено**
- Копия `tourister_servis_copy` (дамп снимка рабочей БД, восстановлен отдельной базой). Рабочая БД в проверке не менялась.
- Счётчики `users / providers / service_offerings`: до сида 412 / 27 / 23; после `-services` 420 / 35 / 31 (+8 во всех трёх); повтор без сброса: ошибка, без изменений; `-services-reset`: 420 / 35 / 31; `-services-clean`: 412 / 27 / 23.
- Гард: `APP_ENV=production` и `APP_ENV=staging` отказывают.
- Свой экземпляр API на порту 8092 против копии (8091 не трогал). `GET /api/v1/businesses?limit=60`: total 19, все 8 demo найдены, категории и города совпадают с заданными. Фильтры: `category=beauty` 2, `city=berlin` 6, `verified=1` 15, `online=1` 5, `q=Світанок` 1. `GET /categories`: 28. Карта: 18 точек, `precision` у точных `exact`, у скрытого `city`.
- `go build ./...`, `go vet ./...`, `go test ./internal/seed/` проходят.
- `go test ./...` против копии: 23 пакета проходят. Падают только три известных smoke-теста: `TestSmoke_contactPaywall`, `TestSmoke_excursionCRUD`, `TestSmoke_adminImpersonateGuide`. Не чинились.
- Контраст считан по формуле WCAG. Подтверждено: белый на `teal` 2.60:1 (не проходит), `muted-light` на белом 2.92:1 (не проходит). `text-muted` на белом 6.01:1 проходит AA, хотя карта относит его к «не проходит». `.btn-primary` в CSS — чёрная кнопка (`ink`), teal-кнопка это `.btn-accent`.

**Осталось**
- В рабочей БД сид не запускался, это делает разработчик: `make seed-services`.
- Браузерная проверка и вид карточек — шаг 1.7.
- Решение, чем заменить белый на teal в `.btn-accent`, `.badge-teal`, `.journal-card__more`, `.excursion-parus-photos__more`, и нужна ли более плотная рамка у `.input` (1.36:1). Правка не делалась: это визуальное решение, не часть шага.
- Копия `tourister_servis_copy` и дамп снимка удалены после проверки, сам API на 8092 остановлен.

### Шаг 1.7 — 2026-12-27, Sonnet 5.6

**Сделано (найдено и исправлено)**
- Демо-фото с ключами `/images/home/*.jpg` сервер не принимал при сохранении формы, а `og:image` вёл на 404. Сид теперь копирует фото из `apps/web/public/images/home` в хранилище под обычными ключами, `-services-clean` удаляет эти файлы. Проверка в API не ослаблялась.
- `POST /account/provider/media` принимал PDF в поле `original`. Теперь отклоняется в обоих полях.
- Крошки `/servis` писали в JSON-LD адреса без `/servis`.
- После переходов внутри SPA на `/servis` оставались серверные canonical, description и og-теги первой страницы.
- `docs/DESIGN-TOKENS.md`: убраны неверные «расхождения с картой», раздел переписан.

**Файлы**
- `backend/internal/seed/{demo_services.go,demo_services_test.go,seed.go}`, `backend/internal/app/app.go`, `backend/internal/http/handlers/businesses.go`
- `packages/discover/src/components/Breadcrumbs.tsx`, `packages/discover/src/lib/seo.tsx`
- `docs/DESIGN-TOKENS.md`, этот файл. Схема БД, форматы API, `.btn-accent`, `.badge-teal`, `.input` не менялись.

**Проверено** (копии БД и проекта, свои экземпляры API и Next)
- `go build`, `go vet`; `go test ./...` — падают только три известных smoke-теста. TypeScript check, тесты `api-client` 17, `discover` 25, `ui-primitives` 3, `npx oxlint` без ошибок, `next build`.
- Миграция на копии с версии 99: Up до 101, Down до 100, снова Up; объявлений 23, вакансий 7, провайдеров 20 на каждом этапе; после Down категории, услуги и объявления совпали с исходными, в отключённых категориях 0.
- Браузер 375/768/1440px: все страницы каталога из задания, фильтры, поиск, сортировка, «Показати ще», карта, пустое состояние, неизвестные адреса, документы, страница бизнеса, форма, кабинет; клавиатура и фокус.
- Путь целиком: гость → регистрация → письмо (по dev-ссылке) → форма с двумя фото → каталог → «Схвалити» модератором → бейдж и фильтр «Перевірені».
- Регрессия `/`, `/svit/`, `/vezu/`, вход, кабинеты гида и перевозчика; `scripts/seo-check.sh` прошёл.
- Демо: сид, очистка (8 бизнесов и их файлы удалены, остальное на месте), повторное создание.

**Осталось (не чинилось, решает разработчик)**
- Белый на teal (`.btn-accent`, `.badge-teal`, значок группы на карте) и бледная рамка `.input`: классы общие. Вариант без новых цветов: текст `ink` на teal или замена на `.btn-primary`.
- Неизвестные адреса `/servis/...` отдают HTTP 200 со страницей «не знайдено» и `noindex` (soft 404). Вариант: статус 404 в `apps/web` при `found: false`.
- Редиректы middleware теряют нестандартный порт (было и раньше).
- Устаревший canonical после переходов SPA, вероятно, есть и в `/svit/`, `/vezu/`: исправлен только `packages/discover`.
- В списке модератора нет ссылки на страницу бизнеса перед «Схвалити».
- Оборванный клиентом запрос каталога пишется в лог уровнем ERROR (`context canceled`).
- В текстах документов (в БД) упоминается `gaido.top`.
- ✅ Решено разработчиком 2026-12-27: новая точка без адреса по умолчанию «район», с адресом — «точная»; явный выбор автора сохраняется (`PointLocationForm.tsx`).

### Шаг 2.1 — 2026-12-27, Opus 5.6

**Сделано**
- Миграция `000102`, кабинет вакансий, публичные список и страница, раскрытие контактов с типом `job`, учёт срока в каталоге, фоновый цикл напоминаний и архива.
- Этап 1 закоммичен и выложен на staging 2026-12-27, пауза ⏸ после 1.7 отмечена.

**Файлы** (в `backend/`)
- Новые: `migrations/000102_jobs_cabinet.sql`; в `internal/`: `domain/job.go`, `repo/postgres/job_repo.go`, `http/handlers/jobs.go`, `service/expiry/expiry.go`, `service/mail/expiring.go`, `app/jobs_test.go`.
- Изменены в `internal/`: `app/app.go` (цикл), `http/router.go`, `http/handlers/{contacts,discover}.go`, `repo/postgres/{business_repo,provider_repo}.go`, `domain/provider.go`, `rbac/policy.csv` (`DELETE` для `ROLE_PROVIDER`), `seed/demo_platform.go`. Старый код вакансий перенесён в новые файлы.
- Фронтенд не менялся: `contact_text` и `contact_url` в `JobItem` необязательны, использует их только `pages/_legacy/JobsPage.tsx`, который не подключён.

**Поля формы и колонки `jobs`**
- Посада `title`, опис `description`, вимоги `requirements`, графік `schedule_text`, мова `language`, оплата `salary_text`, місто `city_id`, контакт `contact_text` и `contact_url` уже были. **Добавлены** умови `conditions`, формат `work_format`, термін `expires_at`, категория `category_id`, а также `published_at` и `reminded_at`.

**Контракты: `GET /api/v1/jobs`** (без входа)
- Параметры: `category` (slug), `city` (slug) или `city_id`, `region_id`, `provider` (**id** бизнеса, не slug), `limit` (24, максимум 60), `offset`. Неизвестные категория, город или бизнес дают пустой список. Сначала новые.
- `{"items":[…],"total":3}`, элемент:
  ```json
  {"id":5,"slug":"volonter-koordynator","provider_id":11,"title":"Волонтер-координатор","company":"UA Help Prague",
   "category":{"slug":"help-ukrainians","name":"Допомога українцям"},"city_id":76,"city_name":"Прага","city_slug":"prague",
   "work_format":"office","description":"…","requirements":"…","conditions":"","schedule_text":"3 дні на тиждень",
   "salary_text":"Добровільно","language":"uk","employment_type":"volunteer","status":"published",
   "published_at":"2026-10-27T17:40:23+01:00","expires_at":"2027-01-26T07:34:38+01:00",
   "business":{"id":11,"slug":"ua-help-prague","name":"UA Help Prague","is_verified":true},
   "contact_channels":["email"]}
  ```
- `category` может быть `null`; `city_id`, `region_id` могут отсутствовать, тогда `city_name` и `city_slug` пусты (удалённая работа). `work_format`: `office|remote|hybrid`.
- `country_id` и `country_name` — страна кандидатов удалённой вакансии; без ограничения `country_id` отсутствует, `country_name` пуст.
- `slug` считает сервер из названия; адрес страницы — `/servis/vakansii/<slug>-<id>`, искать по `id` после последнего дефиса.
- `language` — свободный текст. У старых записей там код `uk`, выводить как «Українська».
- `contact_text` и `contact_url` из ответа убраны.

**Контракты: `GET /api/v1/jobs/{id}`**: тот же объект без обёртки. 404 `NOT_FOUND`, если вакансия просрочена, закрыта или бизнес не виден в каталоге.

**Контракты: `POST /api/v1/contacts/reveal`** `{"type":"job","id":5}` → например `{"email":"hr@example.com"}`; ключи те же, что в `contact_channels`. Отдаются контакты вакансии, а если их нет — контакты бизнеса. Ошибки: 404 (вакансия не видна или контакты закрыты платным размещением), 403 (бот), 429 `RATE_LIMITED`. В `ContactTarget` (`useRevealContacts.ts`) добавить `'job'`.

**Контракты: кабинет `/api/v1/account/provider/jobs`** (вход)

| Метод и путь | Ответ |
|---|---|
| `GET /` | 200 `{"items":[…]}`, все статусы, без страниц |
| `POST /` | 201, объект вакансии; 10 в минуту и 30 в час |
| `GET /{id}`, `PUT /{id}` | 200, объект вакансии |
| `POST /{id}/close`, `POST /{id}/extend` (без тела) | 200, объект вакансии |
| `DELETE /{id}` | 200 `{"status":"deleted"}` |

- Объект — как в открытом ответе, плюс `contact_text`, `contact_url`, `is_visible` (видят ли её посетители). `status`: `published|closed|archived`.
- Тело `POST` и `PUT`:
  ```json
  {"title":"Перукар","category":"beauty","work_format":"office","city_id":77,"description":"…","requirements":"","conditions":"",
   "schedule_text":"Пн–Пт","salary_text":"","language":"Українська","contact_text":"hr@example.com","contact_url":"","term_days":30}
  ```
- `country_id` (необязательно) — страна кандидатов, только для `remote`, иначе отбрасывается; неизвестная страна — ошибка поля `country_id`.
- **`PUT` заменяет форму целиком**, пропущенное поле очищается; исключение — `term_days`: без него срок прежний.
- Обязательны `title` (3–150), `category`, `description`; `city_id` — кроме `remote`. Пустой `work_format` = `office`. Тексты до 5000, `schedule_text`, `salary_text`, `contact_text` до 255, `language` до 50, `contact_url` до 500.
- `contact_text` — телефон, e-mail или `@нікнейм` Telegram; `contact_url` — `http(s)`. Если пусты оба, показываются контакты бизнеса.
- `term_days` 7–30, по умолчанию 30. При правке действует только для активной вакансии и отсчитывается от сегодня.
- `close` на закрытой или архивной ничего не меняет. `extend` ставит срок 30 дней от сегодня (не прибавляет к остатку) и возвращает в список закрытую или архивную.
- Ошибки: 400 `VALIDATION_ERROR` с `error.details.fields[{field,message}]` (у нечитаемого JSON — без `details`); 401; 403 `PROVIDER_REQUIRED` (нет бизнеса в каталоге), `PROVIDER_BLOCKED`, `ROLE_REVOKED`; 404 `NOT_FOUND` (нет или чужая); 429 `RATE_LIMITED`. Заблокированный может читать, но не менять.

**Напоминания и архив**
- Цикл раз в 5 минут. За 3 дня — уведомление `JOB_EXPIRING` с `{"job_id","title","expires_at"}` и письмо; по истечении — `archived`. Из открытых ответов вакансия исчезает сразу по сроку, не дожидаясь цикла.
- Отметка `reminded_at` и уведомление пишутся одним запросом с блокировкой строки, поэтому второй экземпляр той же вакансии не возьмёт. **Письмо отправляется не более одного раза:** если почта отказала, оно не повторяется, уведомление остаётся. После сбоя проход останавливается, остальные ждут следующего.
- Не напоминается заблокированным, со снятой ролью и удалённым.
- **Для шага 3.1:** добавить `expiry.Kind` в `startListingExpiryLoop` (`app.go`) с функциями по образцу `ClaimExpiryReminder` и `ArchiveExpired`; сроки — `domain.ListingTermDays` и `ListingReminderDays`.
- При `APP_ENV=test` цикл не запускается, чтобы тесты не слали настоящих писем; тест вызывает проход сам с подставной почтой.

**Решения и отклонения**
- Старым вакансиям `published_at` = `created_at`, категория взята у основной услуги бизнеса, срок 30 дней от миграции.
- Вакансии без бизнеса (в локальной БД 3 из 7) из открытого списка пропали: видимого бизнеса у них нет. Записи не удалены.
- Дата публикации обновляется при продлении только после истечения срока, чтобы «закрыть и продлить» не поднимало вакансию в списке.
- Turnstile на вакансии не ставился: его проходит отправка бизнеса, без которой вакансию не создать.
- `employment_type` форма не меняет, старое значение сохраняется.

**Проверено** (копии локальной БД, удалены)
- Миграция Up → Down → Up: вакансий 7, опубликованных 7 на каждом этапе, контрольная сумма прежних колонок не изменилась.
- `go build ./...`, `go vet ./...` проходят. Полный набор тестов запущен тремя параллельными частями: падают только три известных smoke-теста. Новые `TestJobs_*` (4) проходят (отдельный прогон с `-race` гонок не нашёл): фильтры и страницы, видимость, контакты, чужой владелец, `blocked`, снятая роль, продление, сбой почты, 8 параллельных проходов, архив.
- Два экземпляра API на одной копии с локальным подставным SMTP: на 3 вакансии 3 письма и 3 уведомления, просроченная ушла в архив.

**Осталось**
- Рабочая локальная БД на версии 101: `000102` применится при `./restart-local.sh`.
- Шагу 2.2: подпись `JOB_EXPIRING` и ссылка в `packages/guides/src/lib/notificationLabels.ts`; типы и методы `api-client`; `'job'` в `ContactTarget`.
- Шагу 2.3: `jobs.provider_id` при удалении бизнеса становится `NULL`, поэтому очистка демо должна удалять вакансии до бизнесов.
- Не проверялись: реальная почта, вид письма в почтовых программах, staging.

### Шаг 2.2 — 2026-12-27, Sonnet 5.6

**Сделано**
- `/account/provider`: раздел «Вакансії» (якорь `#vakansii`): список со статусом и сроком, форма, закрыть, продлить / опубликовать снова, удаление с подтверждением в строке. Форма правки заполняется свежим `GET /{id}`, ошибки у полей, введённое сохраняется.
- `/servis/vakansii` (фильтры в `?category=&city=`, «Показати ще», пустое состояние) и `/servis/vakansii/<slug>-<id>`: «Відгукнутися», исправление slug, «не знайдено» с `noindex`.
- Вкладки «Про бізнес» / «Вакансії (N)» на странице бизнеса (`?tab=vakansii`), бейдж «Є вакансії · N», фильтр `jobs=1`, пункт «Вакансії» в шапке.
- Вопрос о вакансиях в `servicesHomeFAQ`, уведомление `JOB_EXPIRING` с подписью и ссылкой.

**Файлы**
- `packages/api-client/src/`: новые `api/jobs.ts`, `api/types/jobs.ts`, `api/jobs.test.ts`; `hooks/useRevealContacts.ts` (`'job'`).
- `packages/discover/src/`: новые `lib/jobs.ts` и тест, `components/jobs/{JobForm,JobsCabinet,JobCard,JobApply}.tsx`, `components/provider/BusinessTabs.tsx`, `pages/{VacanciesPage,VacancyPage}.tsx`; изменены `routes.tsx`, `pages/ProviderPage.tsx`, `pages/provider/ProviderAccountPage.tsx`, `components/{DiscoverHeader,NotificationsPanel}.tsx`, `components/catalog/{BusinessCard,CatalogFilters}.tsx`, `lib/catalogUrl.ts` и тест.
- `packages/guides/src/`: `lib/notificationLabels.ts`, `components/NotificationsPanel.tsx`.
- `backend/internal/`: `http/handlers/seo_copy.go`, `service/mail/expiring.go`, `app/businesses_seo_test.go`.

**Решения и отклонения**
- Вкладки появляются, только если у бизнеса есть вакансии или открыт адрес `?tab=vakansii` (тогда «Відкритих вакансій зараз немає»). На вкладке до 60 вакансий, без «Показати ще».
- Заблокированный бизнес видит список вакансий без кнопок изменения.
- Письмо и уведомление ведут на `/servis/account/provider#vakansii`. Без входа якорь после логина теряется: открывается кабинет сверху.
- Discover-панель уведомлений имеет свой список подписей, `JOB_EXPIRING` добавлен в оба.
- Тест `TestServicesSEO_catalogPages` запрещал упоминать вакансии в JSON-LD корня; теперь требует вопрос о вакансиях.
- Go для `/seo/page-meta` не менялся: новые страницы от него не зависят.

**Проверено** (копии проекта и БД, свои API и Next на 8097 и 5197; удалены)
- TypeScript check, тесты `api-client` 20, `discover` 30, `ui-primitives` 3, `guides` 54; `npx oxlint` — 7 старых предупреждений, в изменённых файлах шага новых нет; `next build`.
- `go build`, `go vet`. `go test ./...` на копии: три известных smoke-теста и исправленный тест шага (после правки пройден повторно вместе с `SEO|Jobs|Businesses|ProviderAccount`).
- Браузер на ширинах 375, 768 и 1440px (не каждый шаг на каждой ширине): создание → список → страница → «Відгукнутися» → правка → закрытие → продление → истечение → удаление; фильтры, бейдж, вкладки с клавиатуры, дозагрузка, пустые состояния, ошибки полей, `PROVIDER_BLOCKED`, `ROLE_REVOKED`, `RATE_LIMITED`; фокус; сохранение формы бизнеса; `/svit/`, `/vezu/` открываются.

**Осталось**
- `apps/web/tsconfig.tsbuildinfo` перезаписан запуском `tsc --noEmit` в папке проекта (был изменён и до шага); в коммит не включать.
- Не проверялись в браузере: `PROVIDER_REQUIRED` (только тест), ссылка в панели уведомлений `/svit`, заблокированный кабинет при загрузке, Safari, Firefox, телефоны, экранный диктор.
- Шагу 2.3: `/vakansii` и страница вакансии в `/seo/page-meta` получают `found: false` — серверный HTML с `noindex`, заголовком «Gaido UA», без canonical. После загрузки SPA ставит свои title, description и canonical и снимает серверный `noindex`. Нужны meta, `JobPosting`, sitemap; тексты брать оттуда же, что и сервер. Неверный slug исправляет только клиент.
- Шагу 2.3: в локальной БД у старых вакансий `salary_text` вида «от 3200 EUR» (русский текст из старых данных).

### Шаг 2.3 — 2026-12-27, Sonnet 5.6

**Сделано**
- `/servis/vakansii` и `/servis/vakansii/<slug>-<id>` в `resolveServicesMeta`: title, description, H1, вводный текст, canonical, крошки. Обе страницы берут эти тексты из `/seo/page-meta`.
- `JobPosting` только на странице вакансии: `title`, `description` (HTML с экранированием: описание, вимоги, умови, графік), `datePosted`, `validThrough`, `hiringOrganization`, `jobLocation`; для удалённой `jobLocationType: TELECOMMUTE`.
- Активные вакансии и сам список в sitemap. Пустой список — `noindex` и вне sitemap. Просроченные, закрытые, вакансии скрытых бизнесов — `found: false`, `noindex`, без разметки, вне sitemap.
- Демо: по одной вакансии у `svitanok-beauty` (на месте, Берлин) и `pravnyk-online` (удалённая). Очистка удаляет их до бизнесов.

**Решения и отклонения**
- **Кэш:** meta страниц вакансий не кэшируется ни в Go (`Cache-Control: no-store`), ни в Next (`cache: 'no-store'` в `pageMeta.ts`). Просроченная вакансия пропадает сразу.
- **Неверный slug:** страница открывается по id (HTTP 200), canonical ведёт на правильный адрес, клиент переписывает URL. Серверного 301 нет: он стоил бы запроса к API на каждый просмотр.
- **Фильтры `?category=&city=`:** canonical, title и H1 — от всего списка.
- **Зарплаты в разметке нет:** поле свободное, сумму и период надёжно не разобрать. `employmentType` и контактов тоже нет.
- **Страна кандидатов** (добавлено после шага по решению разработчика): необязательное поле `jobs.country_id` в миграции `000102`, только для удалённой работы (для других форматов сервер его очищает). Показывается на странице и карточке («кандидати з країни: …»). Если задана — `applicantLocationRequirements` + `TELECOMMUTE` без `jobLocation`, город не нужен. Если пусто — разметка только при городе (`jobLocation`); удалённая без города и страны `JobPosting` не получает. Гибридная — без `TELECOMMUTE`.
- Контакты, которые автор сам вписал в описание, видны и на странице, и в разметке; они не вырезаются.
- Демо-вакансии создаются с `reminded_at`: письма на демо-адреса (`example.com`) не уходят.
- **Исправление шага 2.1:** первый проход напоминаний теперь через 30 с после старта (`app.go`). Раньше `cmd/seed` при каждом запуске начинал проход и тут же закрывался: вакансия могла остаться отмеченной, а письмо — не уйти.

**Файлы**
- Новые: `backend/internal/http/handlers/seo_jobs.go`, `backend/internal/app/jobs_seo_test.go`.
- Изменены: `backend/internal/http/handlers/{spa_section_meta,seo_page_meta,seo}.go`, `backend/internal/repo/postgres/job_repo.go` (`ListSitemapJobs`), `backend/internal/app/{app.go,businesses_seo_test.go}`, `backend/internal/seed/{demo_services,demo_services_test}.go`, `packages/discover/src/pages/{VacanciesPage,VacancyPage,CatalogPage,ProviderPage}.tsx`, `packages/discover/src/lib/seo.tsx` (`parseJsonLd`), `apps/web/src/lib/pageMeta.ts`.

**Проверено** (копия проекта и две копии БД, свои API, Next и подставной SMTP; всё убрано)
- `go build`, `go vet`; `go test ./...` — падают только три известных smoke-теста. TypeScript check, тесты `api-client` 20, `discover` 30, `ui-primitives` 3, `guides` 54, `npx oxlint` (только старые предупреждения), `next build`.
- Миграция `000102` Up → Down → Up: версии 102 → 101 → 102; вакансий 7 (все `published`), контрольная сумма прежних колонок та же, провайдеров 27, пользователей 412.
- Сид: users/providers/jobs/offerings 412/27/7/23 → 420/35/9/31; повтор — ошибка без изменений; reset — 420/35/9/31; clean — 412/27/7/23.
- Браузер (375, 768, 1440px; не каждый шаг на каждой ширине): создание с ошибками полей → список → страница → «Відгукнутися» → фильтры → бейдж и `jobs=1` → вкладка с клавиатуры и фокус → напоминание (одно, письмо в подставной SMTP) → архив → «Опублікувати знову» → пустой список. `PROVIDER_REQUIRED`, кабинет заблокированного при загрузке, ссылка `JOB_EXPIRING` в панелях `/servis/` и `/svit/`.
- Регрессия: `/`, `/svit/`, `/vezu/`, `/servis/`, сохранение формы бизнеса, вход, кабинеты гида и перевозчика; `scripts/seo-check.sh http://localhost:…`.
- **Нарушение запрета:** первый запуск `seo-check.sh` был без аргумента, а его адрес по умолчанию — прод `gaido-ua.com`. Ушли только запросы на чтение (GET/HEAD).

**Проверка страны кандидатов**
- `go build`, `go vet`, `go test ./...` (только три известных smoke-теста), TypeScript check, тесты `api-client` 20, `discover` 31, `ui-primitives` 3, `guides` 54, `next build`, миграция Up → Down → Up на копии.
- Браузер на копии (375px): выбор, смена и очистка страны, скрытие поля для «На місці», строка в кабинете и на странице вакансии. Разметка проверена в HTML.

**Осталось (не чинилось)**
- Разметка не проверялась инструментом Google (Rich Results Test): это можно сделать после выкладки на staging.
- Неизвестные и просроченные адреса отдают HTTP 200 с `noindex` (soft 404, было и раньше).
- Заголовок вкладки некоторых страниц кабинета — просто «Gaido UA» (старое).
- Корень каталога в серверном HTML не ссылается на `/servis/vakansii` (страница есть в sitemap).

**Шагу 3.1**
- Миграция `000103`. Напоминания: добавить `expiry.Kind` в `startListingExpiryLoop`.
- Для SEO объявлений (3.5): страницы со сроком добавить в `isVacancyPath` (`seo_jobs.go`) и `LIVE_PATH` (`pageMeta.ts`), иначе они будут кэшироваться.
- Демо-объявления удалять до бизнесов и пользователей; `reminded_at` у них заполнять сразу.

### Шаг 3.1 — 2026-12-27, Opus 5.6

**Сделано**
- Миграция `000103`, API автора, открытые список и страница, «Рекомендую», модерация, `contacts/reveal` с типом `classified`, приём жалоб, напоминания и архив, обработка удалённого аккаунта.
- Этап 2 закоммичен и выложен на staging 2026-12-27, пауза ⏸ после 2.3 отмечена.

**Файлы** (в `backend/`)
- Новые: `migrations/000103_classifieds.sql`; в `internal/`: `domain/classified.go`, `repo/postgres/{classified_repo,complaint_repo}.go`, `http/handlers/{classifieds,complaints}.go`; тесты `app/classifieds_test.go`, `repo/postgres/classified_repo_test.go`.
- Изменены в `internal/`: `app/app.go` (цикл), `http/router.go`, `http/handlers/{handlers,contacts,jobs,businesses}.go`, `repo/postgres/{job_repo,provider_admin,user_repo}.go`, `service/mail/expiring.go`, `app/businesses_test.go`. В `jobs.go`, `job_repo.go`, `businesses.go` и `expiring.go` только выделен общий код, поведение прежнее.
- `rbac/policy.csv` не менялся: `/api/v1/moderator/*` там уже разрешён модератору, а админ наследует его права. Проверено тестом. Маршруты `/account/classifieds`, `/complaints` требуют только входа, как `/account/provider/*`.

**Таблицы**
- `classified_categories` (`slug`, `name`, `sort_order`) — единственное место со slug и названиями: `kids` Дитячі товари, `clothes` Одяг, `furniture` Меблі, `electronics` Техніка, `auto` Авто, `housing` Житло, `services` Послуги, `home` Речі для дому, `other` Інше. С категориями каталога не связаны.
- `classifieds`, `classified_photos`, `classified_recommendations`, `classified_submissions` (журнал отправок для лимита).

**Статусы: кто и куда переводит**

| Действие | Из | В |
|---|---|---|
| Автор: создание, любая правка | любой | `pending` |
| Модератор: publish | `pending`, `rejected` | `published` |
| Модератор: reject | `pending` | `rejected` |
| Модератор: unpublish (снятие) | `published`, `archived` | `rejected` |
| Автор: withdraw (снятие) | `published`, `archived` | `archived` |
| Автор: extend | `published`, `archived` | `published` |
| Цикл по сроку | `published` | `archived` |

- **Продление архивного — без модерации:** в архив попадает только одобренный текст, а любая правка ведёт в `pending`. Поэтому `pending` и `rejected` нельзя ни продлить, ни снять (409), их можно удалить.
- **Правка отклонённого** возвращает его в `pending`; автор причину больше не видит, модератор видит прежнюю.
- **Снятие модератором — это `rejected`, а не `archived`:** иначе автор вернул бы объявление кнопкой «продлить».
- **Модератор публикует ту версию, которую видел:** `revision` растёт с каждой правкой, несовпадение → 409.
- Срок: 30 дней от публикации. Правка внутри срока после одобрения сохраняет прежние дату и срок (правкой нельзя поднять объявление в списке). Если срок за время проверки вышел, отсчёт новый. `extend` ставит 30 дней от сегодня, дату публикации обновляет только после истечения.

#### Контракты для 3.3 (страницы, форма, «Мої оголошення»)

**`GET /api/v1/classifieds/categories`** → `{"items":[{"slug":"kids","name":"Дитячі товари"},…]}`, порядок готов к выводу.

**`GET /api/v1/classifieds`** (без входа; с входом заполняются `is_own`, `is_recommended`)
- Параметры: `rubric` (`seek|give|sell`), `category`, `city` (slug) или `city_id`, `q` (заголовок и описание, до 100 символов), `limit` (24, максимум 60), `offset`. Неизвестное значение фильтра даёт пустой список. Сначала новые.
- `{"items":[…],"total":1}`, элемент:
  ```json
  {"id":3,"slug":"dytiachyy-vizok","rubric":"sell","category":{"slug":"kids","name":"Дитячі товари"},
   "title":"Дитячий візок","description":"Майже новий","price":120.5,"currency":"EUR",
   "city_id":77,"city_name":"Берлін","city_slug":"berlin","photos":["<public_key>"],"status":"published",
   "published_at":"2026-12-27T09:00:22+01:00","expires_at":"2027-01-26T09:00:22+01:00",
   "author":{"name":"Олена К."},"recommendations_count":0,"is_recommended":false,"is_own":false,
   "contact_channels":["telegram"]}
  ```
- `price` и `currency` равны `null` у «Шукаю» и «Дарую». `photos` — ключи для `resolveMediaUrl`, до 5, может быть `[]`. `city_id` может отсутствовать, если город удалён.
- `slug` считает сервер; адрес `/servis/forum/ogoloshennia/<slug>-<id>`, искать по `id` после последнего дефиса.

**`GET /api/v1/classifieds/{id}`** — тот же объект без обёртки. 404 `NOT_FOUND`: нет, не опубликовано, просрочено, автор удалён или заблокирован. Автору неопубликованное показывать через кабинетный `GET`.

**`PUT` и `DELETE /api/v1/classifieds/{id}/recommendation`** (вход, без тела) → `{"is_recommended":true,"recommendations_count":1}`. Повтор ничего не меняет. 403 `OWN_CLASSIFIED`, 404.

**`POST /api/v1/contacts/reveal`** `{"type":"classified","id":3}` → `{"telegram":"@olena_k"}`. Ошибки как у вакансий: 404, 403 (бот), 429. Автор видит свои контакты в любом статусе. В `ContactTarget` добавить `'classified'`.

**Кабинет `/api/v1/account/classifieds`** (вход; бизнес не нужен)

| Метод и путь | Ответ |
|---|---|
| `GET /` | 200 `{"items":[…]}`, все статусы, без страниц |
| `POST /` | 201, объект; 5 в минуту и 30 в час |
| `GET /{id}`, `PUT /{id}` | 200, объект |
| `POST /{id}/withdraw`, `POST /{id}/extend` (без тела) | 200, объект |
| `DELETE /{id}` | 200 `{"status":"deleted"}` |
| `POST /media` | 201 `{"public_key":"….jpg"}`; multipart `file`, 30 в минуту, PDF отклоняется |

- `PUT`, `DELETE`, `withdraw`, `extend` и «Рекомендую» вместе — до 30 в минуту.
- Объект — как в открытом ответе, плюс `contact_text`, `contact_url`, `is_visible`, `reject_reason` (только при `rejected`), `created_at`. До первой публикации `published_at` и `expires_at` равны `null`.
- Тело `POST` и `PUT` (`PUT` заменяет форму целиком, `turnstile_token` нужен только в `POST`):
  ```json
  {"rubric":"sell","category":"kids","title":"Дитячий візок","description":"Майже новий","price":120.5,"currency":"EUR",
   "city_id":77,"contact_text":"@olena_k","contact_url":"","photos":["<public_key>"],"turnstile_token":"…"}
  ```
- Обязательны `rubric`, `category`, `title` (3–120), `description` (до 3000), `city_id` и хотя бы один контакт. `contact_text` — телефон, e-mail или `@нікнейм`; `contact_url` — `http(s)`.
- `price` и `currency` обязательны для `sell` (от 0,01 до 100 000 000; `EUR|UAH|USD|PLN`, как у туров). Для других рубрик присланная цена отбрасывается.
- Ошибки: 400 `VALIDATION_ERROR` с `error.details.fields[{field,message}]`; 400 `TURNSTILE_FAILED`; 503 `TURNSTILE_UNAVAILABLE`; 401; 403 `ACCOUNT_BLOCKED`; 404 `NOT_FOUND` (нет или чужое); 409 `CLASSIFIED_STATUS`; 429 `RATE_LIMITED`; 429 `CLASSIFIED_DAILY_LIMIT` с `Retry-After` и `error.details` `{"limit":3,"retry_at":"…"}`. Токен одноразовый: после любой ошибки `POST` виджет обновить.

**`POST /api/v1/complaints`** (вход, 5 в минуту и 20 в сутки) `{"target_type":"classified","target_id":3,"reason":"Шахрайство"}` → 201 `{"id":1,"status":"open"}`
- `target_type`: `classified|job|provider`; цель должна быть видна всем. `reason` 3–1000 символов.
- 409 `COMPLAINT_EXISTS` (прежняя жалоба ещё открыта), 403 `OWN_TARGET`, 403 `ACCOUNT_BLOCKED`, 404, 400 с полем `target_type` или `reason`, 429.

**Уведомления автору** (подписи и ссылки добавить в `notificationLabels.ts` и в discover-панель)
- `CLASSIFIED_PUBLISHED`, `CLASSIFIED_REJECTED`, `CLASSIFIED_UNPUBLISHED`: `{"classified_id","title","slug","reason"}`.
- `CLASSIFIED_EXPIRING`: `{"classified_id","title","expires_at"}`.
- **Письмо о сроке ведёт на `/servis/account/ogoloshennia`** — страница «Мої оголошення» должна быть по этому адресу (или изменить `mail/expiring.go`).

#### Контракты для 3.2 (модерация; роли модератор и админ, маршруты одни на обоих)

- `GET /api/v1/moderator/classifieds` — `status` (`pending|published|rejected|archived`, неизвестный → 400), фильтры, `limit`, `offset` как в открытом списке. `{"items":[…],"total":1}`; в `pending` сначала давние. Число в очереди — `total` при `status=pending&limit=1`.
- Объект — как в кабинете, плюс `user_id`, `author_login`, `revision`, `updated_at`; `reject_reason` виден всегда (у `pending` — прежняя причина). `is_own` и `is_recommended` здесь всегда `false`.
- `GET /api/v1/moderator/classifieds/{id}` — тот же объект в любом статусе: у неопубликованного нет открытой страницы, для ссылки из «Скарг» брать его.
- `POST …/{id}/publish` `{"revision":1}` — `revision` из просмотренного объекта. 409 `REVISION_CONFLICT`: автор изменил текст, перечитать.
- `POST …/{id}/reject` и `POST …/{id}/unpublish` `{"reason":"Заборонений товар"}` — причина 3–500 символов, иначе 400 с полем `reason`.
- Ответ действий — 200 и объект. Общие ошибки: 401, 403 `FORBIDDEN`, 404, 409 `CLASSIFIED_STATUS`.
- Аудит: `CLASSIFIED_PUBLISHED|REJECTED|UNPUBLISHED`, `entity_type` `classified`, в `new_value` статус, версия и причина.
- Список жалоб (`/admin/complaints`, `/moderator/complaints`): добавлено поле `target` — `{"title","slug","status"}` для `classified`, `null` для других типов и удалённых объявлений. Прежние поля не изменились.

#### Для 3.4 (демо)

- Вставлять прямо в БД: `classifieds` (`user_id`, `rubric`, `category_slug`, `title` до 120, `description`, `city_id`, `contact_text`, `status='published'`, `published_at`, `expires_at`, **`reminded_at=NOW()`**, чтобы не ушли письма) и `classified_photos` (`classified_id`, `sort_order` 0–4, `storage_key`).
- `price` и `currency` заполнены у `sell` и `NULL` у остальных, иначе сработает CHECK. В `classified_submissions` писать не нужно.
- Удаление пользователей каскадом удаляет их объявления, фото и голоса. Жалобы на демо-объявления (`complaints.target_type='classified'`) удалять отдельно, до объявлений.

#### Для 3.5 (SEO)

- Условие видимости — `classifiedVisibleSQL`, slug — `classifiedSlug` (`classified_repo.go`). Метода для sitemap пока нет, образец — `ListSitemapJobs`.
- Страницы объявлений добавить в `isVacancyPath` и `LIVE_PATH`, иначе они будут кэшироваться.

**Решения и отклонения**
- **Лимит 3 за 24 часа:** скользящее окно. Счёт идёт в отдельной таблице `classified_submissions` под блокировкой строки пользователя, поэтому удаление объявления попытку не возвращает. Ошибки формы и Turnstile попытку не тратят, правка тоже.
- **«Свои» ключи фото:** проверки, кто загрузил файл, в проекте нет. Использована та же проверка, что у бизнеса: формат ключа и наличие файла.
- **Файлы фото** при правке и удалении остаются в хранилище, как в других разделах. Удалять их без проверки владельца опасно: в объявление можно вписать чужой ключ.
- **Удаление аккаунта** (`SoftDelete`): объявления уходят в архив, их контакты стираются, голоса удаляются; текст и фото остаются в БД для разбора жалоб.
- **Блокировка автора** — это `users.status`, отличный от `ACTIVE`. Сейчас в админке нет действия, которое его ставит. Блокировка бизнеса на форум не влияет.
- **Имя автора:** «Олена К.»; если есть только фамилия — «Користувач». Логин, фото и id не отдаются.
- Контакты объявлений не зависят от платного размещения. Контакты, вписанные автором в описание, не вырезаются: их видит модератор.
- Жалобы: дубль — пока прежняя открыта; после рассмотрения можно пожаловаться снова. Уникальный индекс в старую таблицу не добавлялся, порядок держит блокировка.
- Down удаляет жалобы и уведомления об объявлениях: после повторного Up номера начнутся с 1 и указывали бы на чужие записи.
- Модераторы не получают уведомлений о новых объявлениях: только очередь.

**Проверено** (четыре копии локальной БД, отдельные базы Redis, почта в копиях отключена; всё удалено, рабочая БД осталась на версии 102)
- Миграция Up → Down → Up: версии 103 → 102 → 103; число строк и контрольные суммы всех прежних таблиц и схема колонок совпали на каждом шаге (пользователей 412, бизнесов 27, вакансий 7).
- `go build ./...`, `go vet ./...` проходят. `go test ./...` запущен частями: падают только три известных smoke-теста на прежних строках (`:368`, `:640`, `:846`).
- Новые тесты: `TestClassifieds_*` (5), `TestComplaints`, `TestClassifiedAuthorName`; прогон с `-race` гонок не нашёл. Покрыты: владелец, видимость статусов, 10 параллельных созданий (прошли 3), обход удалением, Turnstile, цена, рекомендации, раскрытие, модерация и права, конфликт версий, аудит и уведомления, жалобы и параллельные дубли, частота, одно напоминание при 8 параллельных проходах и сбое почты, архив, продление, удаление аккаунта, отсутствие контактов и фамилии в открытых ответах.
- Отдельный процесс API на копии: цикл сам отправил просроченное в архив и создал уведомление `CLASSIFIED_EXPIRING`; примеры ответов выше сняты с него.

**Не проверено:** настоящая почта и вид письма, настоящие ключи Turnstile, staging, нагрузка на поиск (`ILIKE` без индекса).

**Осталось (не чинилось)**
- Рабочая локальная БД на версии 102: `000103` применится при `./restart-local.sh`.
- **Старая ошибка аудита:** `audit_logs.new_value` имеет тип JSONB, а часть действий (жалобы, услуги, удаление аккаунта, роли и другие) передаёт туда обычную строку. Запись отклоняется, ошибка игнорируется: этих действий в журнале нет. Новые действия форума пишут JSON и сохраняются.
- Чешских крон, фунтов и франков в списке валют нет: он общий с турами (`tour.Currencies`).

### Шаг 3.2 — 2026-12-27, Sonnet 5.6

**Сделано**
- Вкладка «Форум» в `/admin` и `/moderator` (режимы `portal` и `services`, как «Скарги»; в `/svit` и `/vezu` её нет): фильтр статуса (по умолчанию «На модерації»), рубрика, поиск, «Показати ще» по 20, число в очереди, «Оновити», пустые состояния, ошибка загрузки.
- Карточка со всеми данными до нажатия, фото крупно (`<dialog>`, стрелки, Esc). Публикация с `revision` показанной версии, отклонение и снятие с причиной 3–500.
- `REVISION_CONFLICT`: объявление открывается отдельно в новой версии, кнопки заблокированы до «Нову версію переглянуто». `CLASSIFIED_STATUS` и удаление автором: перечитывание и объяснение. Автоматически ничего не публикуется.
- «Скарги»: у объявления кнопка, открывающая его во вкладке «Форум» по id, статус и для опубликованных «Відкрита сторінка»; `target: null` — «видалене». У модератора в жалобах теперь видна причина.

**Файлы** (в `packages/`)
- Новые: `portal/src/components/AdminClassifieds.tsx`; `api-client/src/api/{classifieds.ts,classifieds.test.ts,types/classifieds.ts}`.
- Изменены: `portal/src/{pages/AdminPages.tsx,components/AdminEntityLists.tsx,layouts/PortalLayout.tsx}`, `discover/src/layouts/DiscoverLayout.tsx`, `api-client/src/api/{admin,client}.ts`.
- API и миграция не менялись.

**Решения и отклонения**
- Вкладка вынесена в отдельный компонент, а не в `AdminEntityLists.tsx` (там уже 1400 строк).
- Очередь не обновляется сама при возврате в окно: модератор решает о том тексте, который видит. Обновление — после действий, смены фильтра и кнопкой «Оновити».
- Обёрткам админки добавлен `min-w-0`: на 375–768px таблицы («Скарги», «Автори», «Оголошення», «Cookie-згода») растягивали всю страницу. Теперь прокручивается только таблица. В обёртках `/svit` и `/vezu` не менялось.

**Проверено** (копия проекта и БД с миграцией 103, свои API и Next, отдельные базы Redis, почта в копии удалена из настроек; всё убрано)
- TypeScript check (`--incremental false`), тесты `api-client` 22, `discover` 31, `ui-primitives` 3, `guides` 54; `npx oxlint` — 7 старых предупреждений; `next build` в копии. Go не менялся и не проверялся.
- Браузер под модератором и админом на 375, 768 и 1440px (не каждый шаг на каждой ширине): публикация, отклонение, снятие, двойное нажатие (один запрос), конфликт версий, смена статуса другим модератором, удаление автором, фильтры, поиск, дозагрузка, пустая очередь, ошибка загрузки, жалоба → объявление, удалённая цель, «Вирішити», фото с клавиатуры, возврат фокуса; записи `CLASSIFIED_*` в «Аудит»; прежние вкладки админа открываются; `/moderator` (portal) и `/svit/moderator`; обычному пользователю — «Доступ заборонено».
- Google Tag Manager и GA убраны из копии после первой части проверки; до этого заходы с `127.0.0.1` могли попасть в аналитику.

**Не проверено:** текст ошибки при обрыве сети после его перевода на украинский, прежние действия вкладок кроме жалоб, Safari, Firefox, телефоны, экранный диктор.

**Шагу 3.3**
- Типы `Classified`, `OwnClassified`, подписи рубрик и статусов — `api-client/src/api/types/classifieds.ts`; публичные и кабинетные методы добавить в `api/classifieds.ts`.
- Ссылка «Відкрита сторінка» в жалобах ведёт на `/servis/forum/ogoloshennia/<slug>-<id>`: до 3.3 там «не знайдено».
- `ContactTarget` `'classified'` и подписи `CLASSIFIED_*` в панелях уведомлений ещё не добавлены.

### Шаг 3.3 — 2026-12-27, Sonnet 5.6

**Сделано**
- `/servis/forum`, рубрики `shukaiu`, `daruiu`, `prodam`, объявление `forum/ogoloshennia/<slug>-<id>` (неверный slug приводится к правильному; неопубликованное и неизвестная рубрика — «не знайдено» с `noindex`).
- Список: категория, город, поиск, состояние в URL, «Показати ще», карточки, пустые состояния. Страница объявления: галерея, текст без HTML, контакты по клику, рекомендация, жалоба.
- Форма с фото (до 5) и Turnstile, «Мої оголошення» (`/servis/account/ogoloshennia`): правка с предупреждением, снять, продлить, удалить. Бизнес не нужен.
- Гость после входа возвращается к форме, кабинету или объявлению.
- Правила и запрещённые темы: `/servis/forum/pravyla`, ссылка из формы, списка и рубрик. **Это рабочий текст: юридически его должен проверить разработчик.**
- Блок форума на главной каталога, «Форум» в `DiscoverHeader` (и меню на телефоне), подписи и ссылки `CLASSIFIED_*` в уведомлениях `/servis` и `/svit`.

**Файлы** (в `packages/`)
- Новые: `discover/src/{lib/classifieds.ts,lib/classifieds.test.ts,components/forum/,pages/{ForumPage,ClassifiedPage,ForumRulesPage,ForumNotFoundPage}.tsx,pages/account/{ClassifiedFormPage,MyClassifiedsPage}.tsx}`.
- Изменены: `api-client/src/{api/classifieds.ts,api/classifieds.test.ts,api/types/classifieds.ts,hooks/useRevealContacts.ts}`; `discover/src/{routes.tsx,layouts/DiscoverLayout.tsx,lib/returnTo.ts,lib/returnTo.test.ts,pages/{AuthPages,CatalogPage}.tsx,pages/provider/ProviderAccountPage.tsx,components/{DiscoverHeader,NotificationsPanel}.tsx,components/catalog/EmptyState.tsx,components/provider/PhotoField.tsx}`; `guides/src/{lib/notificationLabels.ts,components/NotificationsPanel.tsx}`.
- Go, API и миграция не менялись.

**Решения и отклонения**
- Возврат после входа обобщён (`rememberReturn`/`pendingReturn`, только пути раздела, срок 1 час); прежние функции для формы бизнеса заменены.
- `PhotoField` получил необязательные `max`, `upload`, `hint`, `EmptyState` — `title`, `action`; прежнее поведение не изменилось.
- Чтобы шапка помещалась на 768px, уменьшены отступы между ссылками (до `lg`).
- Фильтр города — тот же `LocationPicker`, что в каталоге: «Скинути фільтри» очищает город, а выбранная в списке страна остаётся.

**Проверено** (копия проекта и БД с миграцией 103, свои API и Next, базы Redis 11–13, настройки почты удалены, GTM и GA убраны из копии до первого открытия; всё убрано)
- TypeScript check (`--incremental false`), тесты `api-client` 24, `discover` 39, `ui-primitives` 3, `guides` 54; `npx oxlint` — 6 старых предупреждений; `next build` в копии.
- Браузер на 375, 768 и 1440px (не каждый шаг на каждой ширине): гость → вход → форма с фото → модерация → публикация → список → страница → контакты → рекомендация → жалоба и повторная жалоба → правка → повторная модерация → снятие → продление → удаление; отказ с причиной; 4-е объявление за сутки; фильтры, поиск, дозагрузка, пустые состояния; `TURNSTILE_FAILED`, `ACCOUNT_BLOCKED`, ошибка поля; клавиатура и фокус в окнах; уведомления в `/servis` и `/svit`; каталог, вакансии, форма бизнеса, `/svit/`, `/vezu/`.
- Модерация в этом прогоне выполнялась запросами к API (админка проверена в 3.2).

**Не проверено:** страница просроченного объявления в браузере (проверена только скрытого «на модерации»), `RATE_LIMITED` в браузере, возврат после регистрации (только после входа), настоящий Turnstile, Safari, Firefox, телефоны, экранный диктор.

**Шагу 3.4:** демо-объявлениям нужны автор, `status=published` и срок в будущем; на главной каталога блок показывает 4 последних, поэтому 6 демо с фото заполнят и его.

**Шагу 3.5**
- Meta, JSON-LD, sitemap и `pageMeta` для `/forum`, рубрик, объявлений и `/forum/pravyla`; сейчас `/seo/page-meta` для них отдаёт `found: false`, заголовки ставит клиент, несуществующее объявление отвечает 200 с `noindex` только после загрузки JS.
- Отменённый клиентом запрос `GET /classifieds` пишется в лог как `ERROR` со статусом 500 (`context canceled`): стоит проверить и не считать это ошибкой.
- Добавить памятку разработчику по форуму, включая юридическую проверку правил.

### Шаг 3.4 — 2026-12-27, Haiku 5.5

**Сделано**
- `backend/internal/seed/demo_services.go`: 6 демо-оголошень форуму, по 2 на рубрику. Сид `-services` создаёт их после бізнесів, в одній транзакції. Авторы — демо-користувачі `biz-demo-<slug>`.
- Набор: «Шукаю» — ремонт пральної машини (Берлін, послуги), кімната в Лісабоні (житло, нік `@demo_…`); «Дарую» — дитячі книжки (Гамбург, дитячі товари), путівники (Краків, інше); «Продам» — дзеркальний фотоапарат 1200 EUR (Берлін, техніка), кемпер на базі VW T2 9500 EUR (Відень, авто).
- Статус `published`; `published_at` від сьогодні до 5 днів тому (різні дати); `expires_at` = `published_at` + 30 днів; `reminded_at = NOW()`, листи не підуть. `price` і `currency` (EUR) тільки у «Продам», в інших `NULL`.
- Фото: 3 оголошення з фото, 3 без. Копії з `apps/web/public/images/home` беруться тим самим способом, що у бізнесів: `journal.jpg` (путівники — читання книжки), `search.jpg` (фотоапарат з телеоб'єктивом), `excursions.jpg` (жовтий VW-кемпер). Ключі фото мають окрему мітку `#demo-classifieds`, тож не збігаються з фото бізнесів.
- Не використано: `transport.jpg` і `services.jpg` (рекламні банери з власним текстом), `about.jpg` (човен на озері, не підходить жодній рубриці). `hero-svit.jpg`, `map.jpg`, `guides.jpg`, `world-bg.jpg` не переглядались: для цього набору не були потрібні.
- Контакти тестові: `+49 000 000 020X`, `@demo_…`, `demo-…@example.com`. Текст українською, апостроф `ʼ`, без контактів у тексті, без тем зі списку заборонених у `/forum/pravyla`.
- Очистка (`-services-clean`, `-services-reset`) у порядку: скарги на демо-оголошення (`complaints.target_type='classified'`, окремо, бо зовнішнього ключа немає) → самі оголошення (фото, голоси, подання — каскадно) → файли їхніх фото, якщо на них більше ніхто не посилається → вакансії → бізнеси і демо-користувачі → файли фото бізнесів, якщо на них більше ніхто не посилається.
- Оголошення, які розробник сам створив під демо-користувачем `biz-demo-%`, видаляються разом із ним. Міток у них немає, тому відрізнити їх від демо не можна.
- Вывод команд и подписи флагов `cmd/seed/main.go`, комментарий в `Makefile`, шапка файла обновлены.

**Файли**
- Змінено: `backend/internal/seed/demo_services.go`, `backend/internal/seed/demo_services_test.go`, `backend/cmd/seed/main.go` (підписи флагів), `Makefile` (коментар), `docs/ROADMAP-SERVIS.md`.
- API, міграції, фронтенд, `apps/web/tsconfig.tsbuildinfo` не чіпались.

**Контракти і рішення**
- `demoPhotoKey` і `copyDemoPhoto` приймають мітку. Ключі фото бізнесів не змінились, тому старі файли сиду відповідають.
- Очистка фото бізнесів тепер перевіряє посилання (раніше файли видалялись безумовно). Для демо це не змінює результату, для спільних файлів — безпечно.
- Оголошення створюються після бізнесів, окремою транзакцією. Якщо цей крок впаде, бізнеси вже є: повтор без `-services-reset` відмовить із підказкою, тож разом із збоєм потрібен reset.

**Проверено**
- `gofmt -l` по змінених файлах порожній. `go build ./...`, `go vet ./...`, `go test ./internal/seed/` проходять. Новий тест `TestDemoClassifiedSpecs_composition` перевіряє рубрики, авторів, категорії, міста, ціни, контакти, апостроф, дати і фото; `TestDemoClassifiedSpecs_photos` перевіряє ключі.
- Копия локальной БД `tourister_forum_copy` (дамп рабочей, восстановлен отдельно) з міграцією `000103` (версія 102 → 103). Рабочая БД лишилась на версії 102, `backend/storage/` не чіпався. Сид запускався з папки без `.env`, медіа в окремій тимчасовій папці, почта і Turnstile вимкнені, Redis — бази 13–15 (порожні).
- Лічильники `users / providers / jobs / classifieds / classified_photos`:
  - до сида: 412 / 27 / 7 / 1 / 0, файлів 0;
  - після `-services`: 420 / 35 / 9 / 7 / 3, файлів 10 (7 фото бізнесів + 3 фото оголошень);
  - повтор без сброса: помилка «демо-бізнеси вже є», без змін;
  - після `-services-reset`: 420 / 35 / 9 / 7 / 3, файлів 10; скарга на демо видалена, скарга на звичайне оголошення на місці;
  - після `-services-clean`: 412 / 27 / 7 / 1 / 0, файлів 0. Одна відмінність — тестова скарга на звичайне оголошення, яку я додав свідомо.
- Обычное оголошение пользователя `tourist1` («Тестове звичайне оголошення копії») после всех прогонов на месте.
- Файл, на который ссылалась тестовая связь обычного оголошения, после очистки остался; остальные файлы демо удалены.
- Свій API на копії (порт 8097, зупинено): `GET /api/v1/classifieds?limit=60` — 6 демо + звичайне; `rubric=sell` 2, `rubric=give` 3 (включно зі звичайним), `rubric=seek` 2, `category=auto` 1, `city=berlin` 2, `q=фотоапарат` 1, `q=кемпер` 1, `city=lisbon&rubric=seek` 1. У відповіді немає `000 000`, `@demo_`, `example.com`, `contact_text`, `contact_url`. Лог API без ERROR і WARN.
- Копия, дамп, бинарники и временные файлы удалены. Процеси свої, чужі (API на 8091, контейнери) не чіпались.

**Не проверено**
- Вид сторінок форуму з демо-даними в браузері (це шаг 3.5 і 1.7-подобная проверка). Письма про завершення термінів не перевірялись: `reminded_at` стоїть, тож не відправляються.
- `gofmt -l` по пакету `internal/seed` показує старі файли, яких я не змінював: `demo_transport_bookings.go`, `extra_cities.go`, `extra_cities_europe.go`, `geo_data.go`, `seed.go`, `world_geo.go`. Не чіпав, це не мій шаг.
- `go test ./...` для всього проекту не запускался: по задаче достаточно `internal/seed`.

**Осталось**
- Разработчику: `make seed-services-reset` в рабочей БД после миграции `000103` (`./restart-local.sh`) создаст и бизнесы, и 6 оголошень. Очистка `make seed-services-clean` удалит и их.
- Для 3.5: страницы демо-оголошень в sitemap и `isVacancyPath` / `LIVE_PATH` (см. журнал 3.1).
- Проверка глазами: страницы `/servis/forum` с демо-даними в браузере на 375/768/1440px — шаг 3.5.

### Шаг 3.5 — 2026-12-27, Opus 5.6

**Сделано: SEO**
- `/servis/forum`, рубрики, `/forum/pravyla` и страница объявления отвечают в `/seo/page-meta`: свои title, description, H1, canonical, крошки, вводный текст. Клиент берёт эти же тексты с сервера (`usePageMeta`), своих копий у него больше нет, включая текст правил.
- На модерации, отклонённые, просроченные, снятые и объявления удалённых авторов: `found: false`, `noindex`, без разметки, вне sitemap; текст, автор и контакты не раскрываются.
- Пустой список и пустая рубрика: `noindex` и вне sitemap. Активные объявления и правила в sitemap. Страницы форума не кэшируются (`isForumPath`, `LIVE_PATH`).
- На корень каталога в серверный HTML добавлены ссылки на вакансии и форум (хвост шага 2.3).

**Сделано: исправления**
- Запрос, отменённый клиентом, больше не пишется как ERROR 500: ответ `499 CLIENT_CLOSED_REQUEST`, обычная запись. Исправлено в форуме, вакансиях и каталоге (`serverError` в `handlers.go`).
- Демо-объявления вычитаны; «Баїша» → «Байша» (и у демо-бизнеса). Ники `@demo_…` заменены на `demo-kimnata@example.com` и `+48 000 000 0203`, тест запрещает ники.
- `/forum/pravyla` вычитана: уточнены формулировки (раньше запрещалась любая помощь при пересечении границы, теперь незаконная), восстановлены отступы между разделами, добавлены загрузка, ошибка и повтор. Юридических норм не добавлено.

**Файлы**
- Новые: `backend/internal/http/handlers/seo_forum.go`, `backend/internal/app/classifieds_seo_test.go`, `packages/discover/src/hooks/usePageMeta.ts`.
- Изменены: `backend/internal/http/handlers/{seo,seo_jobs,seo_page_meta,spa_section_meta,handlers,classifieds,jobs,businesses}.go`, `backend/internal/{apperrors/errors.go,repo/postgres/classified_repo.go,app/businesses_seo_test.go,seed/demo_services.go,seed/demo_services_test.go}`, `apps/web/src/lib/pageMeta.ts`, `packages/discover/src/pages/{ForumPage,ClassifiedPage,ForumRulesPage}.tsx`.
- API и миграция `000103` не менялись.

**Решения и отклонения**
- Из разметки только `BreadcrumbList`. `Product`/`Offer` не добавлены: среди объявлений есть жильё и услуги, а состояния, наличия и данных продавца форма не знает.
- Имени автора и контактов в meta нет даже у опубликованного объявления.
- Текст правил хранится в Go (`seo_forum.go`), править его там.

**Права доступа** (41 маршрут трёх этапов × 6 ролей, расхождений нет)

| Маршруты | Гость | Турист | Владелец бизнеса | Чужой владелец | Модератор | Админ |
|---|---|---|---|---|---|---|
| Открытые списки, карточки, категории | 200 | 200 | 200 | 200 | 200 | 200 |
| Объявление на модерации по прямой ссылке | 404 | 404 | 404 | 404 | 404 | 404 |
| Свой бизнес (`/account/provider`, форма и фото) | 401 | доступ есть | доступ есть | доступ есть | доступ есть | доступ есть |
| Вакансии бизнеса (`/account/provider/jobs…`) | 401 | 403 `PROVIDER_REQUIRED` | свои — 200 | чужие — 404 | 403 `PROVIDER_REQUIRED` | 403 `PROVIDER_REQUIRED` |
| Контакты опубликованного объявления | 200 | 200 | 200 | 200 | 200 | 200 |
| Кабинет объявлений (`/account/classifieds…`) | 401 | чужое — 404 | своё — 200 | чужое — 404 | чужое — 404 | чужое — 404 |
| Рекомендация, жалоба | 401 | 200 | своё — 403 | 200 | 200 | 200 |
| Модерация (`/moderator/classifieds…`, `/moderator/complaints`) | 401 | 403 | 403 | 403 | 200 | 200 |

Контакты объявления на модерации видит только автор.

**Проверено** (копия проекта и пять копий БД, отдельные базы Redis и папка медиа, почта отключена, GTM и GA убраны до первого открытия)
- `go build`, `go vet` проходят. `go test ./...`: падают три известных smoke-теста (`:368`, `:640`, `:846`) и ещё два, `TestSmoke_carrierCreateGeoCity` и `TestSmoke_guideCreateGeoCity`: они обращаются к внешнему Nominatim, а он ограничивал запросы. С локальной заглушкой вместо него оба проходят.
- TypeScript check: 0 ошибок. Тесты `api-client` 24, `discover` 39, `guides` 54, `ui-primitives` 3. `npx oxlint`: только старые предупреждения. `next build` проходит.
- Миграции на копии: 103 → 102 → 101 → 100 → 103. Прежние данные вакансий, услуг, бизнесов, категорий, пользователей и экскурсий не изменились.
- Сид, повтор (отказ без изменений), reset, clean: после очистки все таблицы равны исходным. С `APP_ENV=staging` команда отказывает.
- HTML без JS, sitemap, robots.txt (лишних совпадений нет), пустой форум, `scripts/seo-check.sh` с локальным адресом.
- Браузер, публичные страницы на 375, 768 и 1440px: `/`, `/svit/`, `/vezu/`, входы, каталог, категория, город, вакансии, бизнес, форум целиком. Один H1, без горизонтальной прокрутки.
- Браузер, форум на 375px: гость → регистрация → письмо (ссылка взята из лога) → возврат к форме с выбранной рубрикой; ошибки полей; `RATE_LIMITED` и лимит 3 в сутки (введённое сохраняется); фото и обложка; правка, продление, снятие, повторная публикация, удаление; просроченное объявление («не знайдено» и «В архіві» у автора); контакты, рекомендация, жалоба; уведомления и причина отказа.
- Админка: публикация с увеличением фото, отклонение, «Скарги»; все вкладки `/admin`, `/svit/admin`, `/servis/admin` (1440px), `/vezu/admin` (768px), `/servis/admin` и `/servis/moderator` (375px) открываются.
- Кабинеты бизнеса (сохранение, вакансии), гида и перевозчика (375 и 1440px, кабинет бизнеса только 375px). Фильтры и карта каталога на 1440px.

**Не проверено:** см. «Открытые вопросы и непроверенное» ниже.

### После шага 3.5 — 2026-12-27, Opus 5.6: вкладки разлогинивали друг друга

- Причина: вкладки отправляли один токен обновления, первая его меняла, второй сервер отвечал «сессии нет» и стирал уже новую cookie.
- Исправление: заменённый токен действует ещё 30 секунд (`RefreshTokenGrace`), повторное использование срок не продлевает. Выход закрывает такие токены сразу, другие устройства остаются в аккаунте. Просроченные токены пользователя удаляются при обновлении.
- Файлы: `backend/internal/repo/postgres/user_repo.go`, `backend/internal/http/handlers/auth.go`, новый `backend/internal/app/auth_refresh_test.go`. Миграции, формат API и фронтенд не менялись. Касается всех разделов: вход общий.
- Проверено на копии БД: шесть одновременных обновлений, истечение, выход. На прежнем коде тест вкладок падает.

## Для разработчика перед коммитом

Этапы 1 и 2 закоммичены и выложены на staging. Ниже памятка по этапу 3 (форум).

**Увидеть локально** (из корня проекта). Перезапуск применит миграцию `000103` к вашей БД:

```bash
./restart-local.sh
```

Демо-бизнесы, вакансии и 6 объявлений (нужен `APP_ENV=development`; `reset` пересоздаёт и ранее созданные, а объявления, которые вы сами добавили под `biz-demo-…`, удалит):

```bash
make seed-services-reset
```

Удалить демо:

```bash
make seed-services-clean
```

**Посмотреть глазами**
- `http://localhost:5175/servis/forum` и рубрики: фильтры, карточки, ширина телефона.
- Страница объявления: фото, «Написати», «Рекомендую», «Поскаржитись».
- `/servis/forum/pravyla`: прочитать текст целиком.
- Под `biz-demo-svitanok-beauty` / `business12345`: `/servis/account/ogoloshennia`, добавить, изменить, снять, продлить, удалить.
- `/servis/admin?tab=forum`: опубликовать, отклонить с причиной; затем уведомление у автора и вкладка «Скарги».
- Исходный HTML объявления: title, canonical, крошки.

**До выкладки на staging**
- Миграция `000103` применяется скриптами деплоя сама. Она только добавляет таблицы, прежние данные не меняет.
- Ключи Turnstile (`TURNSTILE_SITE_KEY`, `TURNSTILE_SECRET_KEY`), если ещё не заданы.
- После выкладки: настоящая почта (срок объявления), Rich Results Test для вакансии и объявления.

**До выкладки на prod**
- Бэкап БД (`scripts/backup-db.sh`). Down миграции `000103` удалит все объявления форума.
- **Юридическая проверка `/servis/forum/pravyla`:** сейчас это рабочий текст.
- Ключи Turnstile для prod.
- Кто и как часто смотрит очередь «Форум»: без модератора объявления не публикуются.
- Старые вакансии: миграция `000102` даст им срок 30 дней, за 3 дня владельцы получат письмо. Проверьте, чьи это записи, и закройте ненужные; вакансии без бизнеса из списка пропадут.

**Разбивка на коммиты**
0. Отдельно, к форуму не относится: `backend/internal/http/handlers/auth.go`, `backend/internal/app/auth_refresh_test.go` и токены в `user_repo.go` — «Вход: параллельные вкладки не разлогинивают друг друга».
1. Бэкенд: `backend/`, `Makefile` — «Форум: миграция, API, модерация, SEO, демо-объявления».
2. Фронтенд: `packages/`, `apps/web/src/lib/pageMeta.ts` — «Форум: страницы, кабинет, админка».
3. Документы: `docs/ROADMAP-SERVIS.md`.

`apps/web/tsconfig.tsbuildinfo` в коммит не включать.

## Открытые вопросы и непроверенное (все этапы)

**Решает разработчик**
- Юридическая проверка правил форума.
- Белый текст на teal (`.btn-accent`, `.badge-teal`, значок группы на карте) и бледная рамка `.input`: контраст ниже нормы, классы общие.
- Неизвестные и просроченные адреса `/servis/...` отдают HTTP 200 с `noindex` (soft 404). Вариант: статус 404 в `apps/web` при `found: false`.
- В списке модератора нет ссылки на страницу бизнеса перед «Схвалити».
- В текстах документов (в БД) упоминается `gaido.top`.
- Нужны ли в форуме чешские кроны, фунты и франки: список валют общий с турами.

**Старые ошибки проекта (не чинились)**
- Аудит: `audit_logs.new_value` (JSONB) отклоняет обычные строки, часть действий в журнал не попадает. Чинит отдельная задача.
- `/auth/refresh` ограничен 30 запросами в минуту с одного IP. Ответ 429 и сбой сервера интерфейс показывает как выход, хотя сессия жива: помогает обновление страницы.
- Падают smoke-тесты `contactPaywall`, `excursionCRUD`, `adminImpersonateGuide`; два теста геокодинга зависят от внешнего Nominatim.
- «Cookie-згода» в `/svit/admin` и `/vezu/admin` растягивает страницу по ширине.
- Заголовок вкладки: на `/servis/login` остаётся от прошлой страницы или «Gaido UA», в админке всегда «Адмін — аналітика».
- Canonical после переходов внутри `/svit/` и `/vezu/`, вероятно, остаётся от первой страницы. `Breadcrumbs` на прочих страницах `/servis` пишет в JSON-LD адреса без `/servis`.
- Редиректы middleware теряют нестандартный порт. Быстрая ошибка БД в meta выглядит как «страницы нет» и живёт в кэше 60 с.
- Файлы фото, удалённых из профиля, остаются в хранилище.
- `npm run lint` падает: `oxlint` не указан в зависимостях.
- В старых демо-вакансиях русский текст «от 3200 EUR» (`demo_platform.go`).

**Не проверено**
- Настоящая почта и вид писем, настоящие ключи Turnstile (и сбой загрузки виджета), возврат после входа через Google и другие OAuth.
- Инструменты Google (Rich Results Test), staging.
- Safari, Firefox, настоящие телефоны, экранный диктор.
- Скорость поиска на большом числе объявлений и вакансий (`ILIKE` без индекса).
- `restart-local.sh` и `make seed-services*` в вашем окружении: те же миграции и команды запускались на копии.
