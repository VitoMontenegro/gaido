-- Футер перевезень за ТЗ v8. Перезаписує опис, контакти підтримки й колонки збереженого footer_transport;
-- телефон і копірайт лишаються. Якщо рядка немає, діє defaultTransportFooter() у handlers/misc.go.

-- +goose Up
UPDATE site_settings
SET value = value || '{
  "description": "Каталог українських перевізників та автобусні квитки.",
  "email": "helpgaido@gmail.com",
  "telegram": "gaido_ua_bot",
  "columns": [
    {
      "title": "Пасажирам",
      "links": [
        {
          "label": "Пошук рейсів",
          "url": "/search"
        },
        {
          "label": "Напрямки",
          "url": "/cities"
        },
        {
          "label": "Мої бронювання",
          "url": "/account/bookings"
        }
      ]
    },
    {
      "title": "Перевізникам",
      "links": [
        {
          "label": "Стати перевізником",
          "url": "/register/driver"
        },
        {
          "label": "Кабінет перевізника",
          "url": "/account/rides"
        },
        {
          "label": "Підписка",
          "url": "/account/carrier/billing"
        }
      ]
    },
    {
      "title": "Правова інформація",
      "links": [
        {
          "label": "Конфіденційність",
          "url": "/legal/privacy"
        },
        {
          "label": "Правила сайту",
          "url": "/legal/site-rules"
        }
      ]
    }
  ]
}'::jsonb
WHERE key = 'footer_transport';

-- Відкат повертає колишні значення за замовчуванням, а не ручні правки з адмінки.
-- +goose Down
UPDATE site_settings
SET value = value || '{
  "description": "Для українців — від українців",
  "email": "",
  "telegram": "",
  "columns": [
    {
      "title": "Пасажирам",
      "links": [
        {
          "label": "Пошук рейсів",
          "url": "/search"
        },
        {
          "label": "Напрямки",
          "url": "/cities"
        },
        {
          "label": "Мої бронювання",
          "url": "/account/bookings"
        }
      ]
    },
    {
      "title": "Перевізникам",
      "links": [
        {
          "label": "Реєстрація",
          "url": "/register/driver"
        },
        {
          "label": "Кабінет",
          "url": "/account/rides"
        },
        {
          "label": "Підписка",
          "url": "/account/carrier/billing"
        }
      ]
    },
    {
      "title": "Право",
      "links": [
        {
          "label": "Конфіденційність",
          "url": "/legal/privacy"
        },
        {
          "label": "Правила сайту",
          "url": "/legal/site-rules"
        }
      ]
    }
  ]
}'::jsonb
WHERE key = 'footer_transport';
