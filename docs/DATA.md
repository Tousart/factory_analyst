# Перечисления

Все перечисления проекта: что означает каждое значение и где оно используется.

Перечисления БД создаются в `backend/migrations/0001_create_enums.up.sql`. В Go они описываются в `backend/internal/models` как именованные строковые типы с константами; Go-тип заводится, когда появляется модель, которая его использует.

## `form_factor` — форма ячейки

БД: `cell_models.form_factor`. Go: `models.FormFactor`. Kafka: `sensors.CellType`.

| Значение | Go-константа | Значение в Kafka | Смысл |
|---|---|---|---|
| `CYLINDRICAL` | `FormFactorCylindrical` | `CELL_TYPE_CYLINDRICAL` | цилиндрическая ячейка (18650, 21700); контролируются диаметр и высота |
| `POUCH` | `FormFactorPouch` | `CELL_TYPE_POUCH` | плоская ячейка в мягкой оболочке; контролируются длина, ширина и толщина |

В Kafka есть ещё `CELL_TYPE_UNSPECIFIED` (0) — значение по умолчанию в proto3. Сообщение с ним некорректно. Форма из сообщения должна совпадать с формой модели в справочнике.

## `ParameterCode` — код показателя

Proto: `sensors.ParameterCode` (`backend/api/sensors/cell_data.proto`), используется в сообщении Kafka и в API `admin`. БД: `parameters.code` (текст, не enum).

| Значение в proto | `parameters.code` | Смысл |
|---|---|---|
| `PARAMETER_CODE_DIAMETER_MM` | `diameter_mm` | диаметр, мм (цилиндрическая) |
| `PARAMETER_CODE_HEIGHT_MM` | `height_mm` | высота, мм (цилиндрическая) |
| `PARAMETER_CODE_LENGTH_MM` | `length_mm` | длина, мм (pouch) |
| `PARAMETER_CODE_WIDTH_MM` | `width_mm` | ширина, мм (pouch) |
| `PARAMETER_CODE_THICKNESS_MM` | `thickness_mm` | толщина, мм (pouch) |
| `PARAMETER_CODE_MASS_G` | `mass_g` | масса, г |
| `PARAMETER_CODE_CELL_TEMPERATURE_C` | `cell_temperature_c` | температура ячейки при измерении, °C |
| `PARAMETER_CODE_OCV_V` | `ocv_v` | напряжение разомкнутой цепи, В |
| `PARAMETER_CODE_ACIR_MOHM` | `acir_mohm` | внутреннее сопротивление на 1 кГц, мОм |

`PARAMETER_CODE_UNSPECIFIED` (0) — значение по умолчанию в proto3, сообщение с ним некорректно.

## `cell_status` — статус ячейки

БД: `cells.status`. Go: `models.CellStatus`. Proto: `analyst.CellStatus` (`CELL_STATUS_<значение>`, `0` — `CELL_STATUS_UNSPECIFIED`), соответствие — мапа `CellStatusModelToProto` в `internal/constants/cell_statuses`.

| Значение | Смысл |
|---|---|
| `NOT_ENOUGH_DATA` | «Недостаточно данных»: данные ещё копятся или так и не пришли. Значение по умолчанию. Такая ячейка идёт на повторный контроль |
| `DEFECT` | «Брак»: хотя бы один полученный показатель вне допуска. Записывается поверх любого статуса |
| `STANDARD` | «Стандарт»: получены все показатели, для которых у модели задан допуск (`tolerances`), и все в допуске. Записывается только поверх `NOT_ENOUGH_DATA` |

Статус не понижается: `NOT_ENOUGH_DATA` → `STANDARD` → `DEFECT`. Обратно он не меняется.

## `alert_level` — уровень алерта

БД: `alert_rules.default_level`, `alerts.level`. Go-типа пока нет.

| Значение | Смысл |
|---|---|
| `WARNING` | предупреждение: проблема есть, но не критична |
| `CRITICAL` | критическая проблема: нужна немедленная реакция. В него перерастает открытый `WARNING`, если держится дольше `escalate_after_seconds` |

## `event_level` — уровень записи в журнале событий

БД: `events.level`. Go-типа пока нет.

| Значение | Смысл |
|---|---|
| `INFO` | штатное событие: статус ячейки определён, статус выдан сортировщику |
| `WARNING` | отклонение без сбоя: брак ячейки, отклонённое сообщение, фрагмент после окончательного статуса |
| `ERROR` | сбой в работе сервиса: ошибка БД, перехваченная паника |
