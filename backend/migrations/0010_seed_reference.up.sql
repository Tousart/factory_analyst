-- Справочные данные для курсовой: три модели ячеек, каталог показателей, допуски и правила алертов.
-- Значения примерные, реалистичного порядка. Точные допуски берутся из паспорта модели
-- и требований ГОСТ Р МЭК 61960-3-2019.

INSERT INTO cell_models (name, form_factor) VALUES
    ('INR21700-50', 'CYLINDRICAL'),  -- моноколёса, электросамокаты
    ('INR18650-30', 'CYLINDRICAL'),  -- самокаты, павербанки
    ('POUCH-5000',  'POUCH');        -- павербанки

-- Коды совпадают с именами полей в backend/api/sensors/cell_data.proto.
INSERT INTO parameters (code, name, unit, param_group) VALUES
    ('diameter_mm',        'Диаметр',                         'мм',  'DIMENSIONS'),
    ('height_mm',          'Высота',                          'мм',  'DIMENSIONS'),
    ('length_mm',          'Длина',                           'мм',  'DIMENSIONS'),
    ('width_mm',           'Ширина',                          'мм',  'DIMENSIONS'),
    ('thickness_mm',       'Толщина',                         'мм',  'DIMENSIONS'),
    ('mass_g',             'Масса',                           'г',   'DIMENSIONS'),
    ('cell_temperature_c', 'Температура ячейки',              '°C',  'TEMPERATURE'),
    ('ocv_v',              'Напряжение разомкнутой цепи',     'В',   'ELECTRICAL'),
    ('acir_mohm',          'Внутреннее сопротивление (1 кГц)', 'мОм', 'ELECTRICAL');

INSERT INTO model_parameters (model_id, parameter_id, min_value, max_value, is_required)
SELECT m.id, p.id, t.min_value, t.max_value, true
FROM (VALUES
    -- INR21700-50
    ('INR21700-50', 'diameter_mm',        21.00, 21.20),
    ('INR21700-50', 'height_mm',          69.95, 70.35),
    ('INR21700-50', 'mass_g',             67.5,  70.5),
    ('INR21700-50', 'cell_temperature_c', 20,    30),
    ('INR21700-50', 'ocv_v',              3.50,  3.65),
    ('INR21700-50', 'acir_mohm',          NULL,  18),
    -- INR18650-30
    ('INR18650-30', 'diameter_mm',        18.23, 18.43),
    ('INR18650-30', 'height_mm',          64.80, 65.20),
    ('INR18650-30', 'mass_g',             45.0,  48.0),
    ('INR18650-30', 'cell_temperature_c', 20,    30),
    ('INR18650-30', 'ocv_v',              3.50,  3.65),
    ('INR18650-30', 'acir_mohm',          NULL,  22),
    -- POUCH-5000
    ('POUCH-5000',  'length_mm',          89.5,  90.5),
    ('POUCH-5000',  'width_mm',           49.5,  50.5),
    ('POUCH-5000',  'thickness_mm',       8.7,   9.3),
    ('POUCH-5000',  'mass_g',             85,    91),
    ('POUCH-5000',  'cell_temperature_c', 20,    30),
    ('POUCH-5000',  'ocv_v',              3.70,  3.90),
    ('POUCH-5000',  'acir_mohm',          NULL,  40)
) AS t (model_name, parameter_code, min_value, max_value)
JOIN cell_models m ON m.name = t.model_name
JOIN parameters  p ON p.code = t.parameter_code;

-- Правила алертов: N событий типа event_type за окно времени.
-- escalate_after_seconds — через сколько открытый алерт перерастает в CRITICAL (NULL — не перерастает).
INSERT INTO alert_rules (event_type, description, threshold_count, window_seconds, default_level, escalate_after_seconds) VALUES
    ('DEFECT_CELL',      'Повышенный брак ячеек',                       2, 60, 'WARNING',  300),
    ('MESSAGE_REJECTED', 'Некорректные сообщения от датчиков',          5, 60, 'WARNING',  300),
    ('PANIC',            'Паника в сервисе, перехваченная recover',     1, 60, 'CRITICAL', NULL);
