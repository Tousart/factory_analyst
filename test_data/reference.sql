-- Тестовые справочные данные: показатели, модели ячеек, допуски, правила алертов.
-- Скрипт можно запускать повторно: строки с теми же id обновляются.
BEGIN;

-- Каталог показателей (соответствие sensors.ParameterCode — docs/DATA.md)
INSERT INTO parameters (id, code, name, unit) VALUES
    (1, 'diameter_mm',        'Диаметр',                          'мм'),
    (2, 'height_mm',          'Высота',                           'мм'),
    (3, 'length_mm',          'Длина',                            'мм'),
    (4, 'width_mm',           'Ширина',                           'мм'),
    (5, 'thickness_mm',       'Толщина',                          'мм'),
    (6, 'mass_g',             'Масса',                            'г'),
    (7, 'cell_temperature_c', 'Температура ячейки при измерении', '°C'),
    (8, 'ocv_v',              'Напряжение разомкнутой цепи',      'В'),
    (9, 'acir_mohm',          'Внутреннее сопротивление (1 кГц)', 'мОм')
ON CONFLICT (id) DO UPDATE SET code = EXCLUDED.code, name = EXCLUDED.name, unit = EXCLUDED.unit;

-- Модели ячеек
INSERT INTO cell_models (id, name, form_factor) VALUES
    (1, 'INR21700-50',   'CYLINDRICAL'),
    (2, 'INR18650-35',   'CYLINDRICAL'),
    (3, 'LP-PCH-216-60', 'POUCH')
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, form_factor = EXCLUDED.form_factor;

-- Допуски (NULL — границы нет)
INSERT INTO tolerances (id, model_id, parameter_id, min_value, max_value) VALUES
    -- INR21700-50
    (1,  1, 1, 20.95, 21.25),
    (2,  1, 2, 70.00, 70.60),
    (3,  1, 6, 66.00, 70.00),
    (4,  1, 7, 15.00, 35.00),
    (5,  1, 8,  3.55,  3.65),
    (6,  1, 9,  NULL, 22.00),
    -- INR18650-35
    (7,  2, 1, 18.25, 18.55),
    (8,  2, 2, 64.80, 65.20),
    (9,  2, 6, 46.00, 50.00),
    (10, 2, 8,  3.55,  3.65),
    (11, 2, 9,  NULL, 35.00),
    -- LP-PCH-216-60
    (12, 3, 3, 215.0, 217.0),
    (13, 3, 4, 101.0, 103.0),
    (14, 3, 5,   7.8,   8.2),
    (15, 3, 6, 860.0, 880.0),
    (16, 3, 8,  3.75,  3.85),
    (17, 3, 9,  NULL,   1.5)
ON CONFLICT (id) DO UPDATE SET model_id = EXCLUDED.model_id, parameter_id = EXCLUDED.parameter_id,
    min_value = EXCLUDED.min_value, max_value = EXCLUDED.max_value;

-- Правила алертов
INSERT INTO alert_rules (id, event_type, description, threshold_count, window_seconds, default_level, escalate_after_seconds) VALUES
    (1, 'CELL_DEFECT',    'Повышенный брак ячеек на линии',                           10, 300, 'WARNING',  600),
    (2, 'CLIENT_ERROR',   'Много некорректных запросов и сообщений от датчиков',       5,  60, 'WARNING',  300),
    (3, 'SERVICE_ERROR',  'Сбои сервиса при обработке запросов',                       3,  60, 'CRITICAL', NULL),
    (4, 'CONSUMER_ERROR', 'Сбои при чтении и обработке данных датчиков из Kafka',      3,  60, 'CRITICAL', NULL)
ON CONFLICT (id) DO UPDATE SET event_type = EXCLUDED.event_type, description = EXCLUDED.description,
    threshold_count = EXCLUDED.threshold_count, window_seconds = EXCLUDED.window_seconds,
    default_level = EXCLUDED.default_level, escalate_after_seconds = EXCLUDED.escalate_after_seconds;

-- Счётчики identity — за явными id, чтобы вставки без id не конфликтовали с ними
SELECT setval(pg_get_serial_sequence('parameters',  'id'), (SELECT max(id) FROM parameters));
SELECT setval(pg_get_serial_sequence('cell_models', 'id'), (SELECT max(id) FROM cell_models));
SELECT setval(pg_get_serial_sequence('tolerances',  'id'), (SELECT max(id) FROM tolerances));
SELECT setval(pg_get_serial_sequence('alert_rules', 'id'), (SELECT max(id) FROM alert_rules));

COMMIT;
