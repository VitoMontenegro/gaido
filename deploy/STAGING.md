# Staging: `staging.gaido-ua.com`

Копия сайта для тестов на той же ВМ, что и прод. Прод остаётся на `main`, `/var/www/tourister`, БД `tourister`, порты `8081`/`3000`.

## Изоляция

| | Прод | Staging |
|---|---|---|
| Ветка | `main` | `staging` |
| Каталог | `/var/www/tourister` | `/var/www/tourister-staging` |
| Git clone | `.../tourister/repo` | `.../tourister-staging/repo` |
| БД | `tourister` | `tourister_staging` (роль `tourister_staging`, без GRANT на прод) |
| Redis | DB 0/1/2 | DB 3/4/5 |
| JWT / cookie | прод-секреты, host-only или как задано | **другие** секреты, `COOKIE_DOMAIN` пустой |
| API / Next | `:8081` / `:3000` | `:8082` / `:3001` |
| Медиа | `/var/www/tourister/storage` | `/var/www/tourister-staging/storage` |
| Telegram / OAuth / news / admin-deploy | как на проде | выключены |
| Индексация | `SITE_INDEXABLE` не задан (=true) | `SITE_INDEXABLE=false` + Basic Auth + `X-Robots-Tag` |

Общий lock: `/var/run/tourister-deploy.lock` — прод и staging деплой не параллелятся.

## Первый подъём

1. DNS: A-запись `staging.gaido-ua.com` → `77.239.127.163`.
2. На ВМ от root (скрипт **не** пишет в `/var/www/tourister` кроме lock):

```bash
# с машины разработчика, когда файлы уже в ветке staging:
./scripts/ssh-prod.sh 'bash -s' < deploy/bootstrap-staging.sh
```

Либо на сервере из clone: `bash /var/www/tourister-staging/repo/deploy/bootstrap-staging.sh` после ручного clone ветки `staging`.

3. Certbot после DNS: `certbot --nginx -d staging.gaido-ua.com`.
4. `nginx -t && systemctl reload nginx`.
5. Деплой кода: `sudo -u deploy /var/www/tourister-staging/repo/deploy/deploy-staging.sh`.

`deploy-staging.sh` сам проверяет имя БД, пути, Redis DB, `SITE_INDEXABLE=false`, пустой `DEPLOY_SCRIPT`, выключенный Telegram. При ошибке — exit 1, прод-unit’ы API/news не рестартит.

Прод: только `deploy/deploy.sh` с `GIT_BRANCH=main`. Он отказывается работать, если `GIT_BRANCH=staging` или `APP_ROOT` содержит `staging`.

## Закрытие от ботов

- nginx: Basic Auth + `X-Robots-Tag: noindex, nofollow, noarchive` на всех ответах.
- Go: `SITE_INDEXABLE=false` → `robots.txt` `Disallow: /` без Sitemap, `/sitemap.xml` 404, все page-meta `noindex`.
- Не добавлять staging в Search Console / Вебмастер. Не ссылаться с прода.

Проверка:

```bash
curl -sS https://staging.gaido-ua.com/robots.txt
curl -sSI https://staging.gaido-ua.com/ | grep -i x-robots
curl -sS https://gaido-ua.com/robots.txt   # прод: Allow + Sitemap
```

## Продвижение staging → main

1. Нет хардкода `Disallow: /` и staging-URL без env-gate. SQL-миграции ревью.
2. PR или merge: `staging` → `main`. Дождаться зелёного CI.
3. Бэкап прод-БД, если есть новые goose-файлы.
4. На сервере **продовый** `deploy.sh` (`GIT_BRANCH=main`, каталог `/var/www/tourister`).
5. Выровнять ветки: `git checkout staging && git merge main && git push`.
6. Не пушить тест-коммиты прямо в `main`. Не менять прод-`GIT_BRANCH` на `staging`.

CI гоняется на `push`/`pull_request` для `main` и `staging` (тесты, без автодеплоя).
