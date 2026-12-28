-- Футер послуг (/servis/): колонки, правові посилання й контакти підтримки.
-- Заповнює лише порожні поля збереженого footer_services, ручні правки з адмінки не чіпає.
-- Якщо рядка немає, діє defaultServicesFooter() у handlers/misc.go.

-- +goose Up
UPDATE site_settings
SET value = jsonb_set(value, '{columns}', '[
  {
    "title": "Сервіси",
    "links": [
      {
        "label": "Каталог сервісів",
        "url": "/katalog"
      },
      {
        "label": "Вакансії",
        "url": "/vakansii"
      },
      {
        "label": "Форум",
        "url": "/forum"
      }
    ]
  },
  {
    "title": "Фахівцям",
    "links": [
      {
        "label": "Додати сервіс",
        "url": "/account/provider"
      },
      {
        "label": "Мої оголошення",
        "url": "/account/ogoloshennia"
      },
      {
        "label": "Правила форуму",
        "url": "/forum/pravyla"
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
      },
      {
        "label": "Правила розміщення",
        "url": "/legal/placement-rules"
      }
    ]
  }
]'::jsonb)
WHERE key = 'footer_services'
  AND (value->'columns' IS NULL OR value->'columns' IN ('null'::jsonb, '[]'::jsonb));

UPDATE site_settings
SET value = jsonb_set(value, '{email}', to_jsonb('helpgaido@gmail.com'::text))
WHERE key = 'footer_services' AND COALESCE(value->>'email', '') = '';

UPDATE site_settings
SET value = jsonb_set(value, '{telegram}', to_jsonb('gaido_ua_bot'::text))
WHERE key = 'footer_services' AND COALESCE(value->>'telegram', '') = '';

UPDATE site_settings
SET value = jsonb_set(value, '{description}', to_jsonb('Каталог україномовних спеціалістів, бізнесів та послуг за кордоном.'::text))
WHERE key = 'footer_services' AND COALESCE(value->>'description', '') IN ('', 'Для українців — від українців');

-- Відкат прибирає лише те, що й досі збігається із записаним вище.
-- +goose Down
UPDATE site_settings
SET value = jsonb_set(value, '{columns}', '[]'::jsonb)
WHERE key = 'footer_services' AND value->'columns' = '[
  {
    "title": "Сервіси",
    "links": [
      {
        "label": "Каталог сервісів",
        "url": "/katalog"
      },
      {
        "label": "Вакансії",
        "url": "/vakansii"
      },
      {
        "label": "Форум",
        "url": "/forum"
      }
    ]
  },
  {
    "title": "Фахівцям",
    "links": [
      {
        "label": "Додати сервіс",
        "url": "/account/provider"
      },
      {
        "label": "Мої оголошення",
        "url": "/account/ogoloshennia"
      },
      {
        "label": "Правила форуму",
        "url": "/forum/pravyla"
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
      },
      {
        "label": "Правила розміщення",
        "url": "/legal/placement-rules"
      }
    ]
  }
]'::jsonb;

UPDATE site_settings
SET value = jsonb_set(value, '{email}', to_jsonb(''::text))
WHERE key = 'footer_services' AND value->>'email' = 'helpgaido@gmail.com';

UPDATE site_settings
SET value = jsonb_set(value, '{telegram}', to_jsonb(''::text))
WHERE key = 'footer_services' AND value->>'telegram' = 'gaido_ua_bot';

UPDATE site_settings
SET value = jsonb_set(value, '{description}', to_jsonb('Для українців — від українців'::text))
WHERE key = 'footer_services' AND value->>'description' = 'Каталог україномовних спеціалістів, бізнесів та послуг за кордоном.';
