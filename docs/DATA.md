# Перечисления

Все перечисления проекта: что означает каждое значение и где оно используется.

Перечисления БД создаются в `backend/migrations/0001_create_enums.up.sql`. В Go они описываются в `backend/internal/models` как именованные строковые типы с константами; Go-тип заводится, когда появляется модель, которая его использует.

## `form_factor` — форма ячейки

БД: `cell_models.form_factor`. Go: `models.FormFactor`. Proto: `sensors.CellType` — в сообщении Kafka и в API `admin` (`GetModelsV1`) и `analyst` (`GetCellV1`); соответствие — `FormFactorModelToProto` в `internal/constants/form_factors`.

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

БД: `log_events.event_level`. Go: `models.EventLevel`. Proto: `log_events.EventLevel` (`EVENT_LEVEL_<значение>`), соответствие — мапы в `internal/constants/log_events`.

| Значение | Смысл |
|---|---|
| `INFO` | штатное событие: успешный вызов ручки, фрагмент ячейки обработан |
| `WARNING` | отклонение без сбоя: ошибка клиента, отклонённое сообщение |
| `ERROR` | сбой в работе сервиса (ошибка БД, Kafka) или брак ячейки |

## Типы событий журнала

БД: `log_events.event_type`, `alert_rules.event_type` (текст). Go: `models.EventType`. Proto: `log_events.EventType` (`EVENT_TYPE_<значение>`), соответствие — мапы в `internal/constants/log_events`. Новый тип события — константа в `models`, значение в proto-enum, строки в обеих мапах и строка в этой таблице.

| Значение | Уровень | Смысл |
|---|---|---|
| `SUCCESS` | `INFO` | штатное событие: вызов gRPC-ручки завершился успешно, консюмер Kafka запущен или остановлен |
| `CLIENT_ERROR` | `WARNING` | ошибка по вине клиента: вызов ручки завершился ошибкой клиента (код, которому в grpc-gateway соответствует HTTP-статус ниже 500), некорректное сообщение из Kafka отброшено |
| `SERVICE_ERROR` | `ERROR` | сбой сервиса при вызове gRPC-ручки |
| `CONSUMER_ERROR` | `ERROR` | сбой сервиса при работе с Kafka: ошибка чтения топика, коммита офсетов, фрагмент ячейки не обработан из-за сбоя (например, ошибки БД) |
| `CELL_PROCESSED` | `INFO` | фрагмент ячейки обработан: показатели сохранены, статус пересчитан, ячейка не стала браком (атрибуты: `cell_id`, `batch_id`, `model_id`, `measurements` — число показателей, `status`) |
| `CELL_DEFECT` | `ERROR` | фрагмент обработан, и ячейка стала браком — пишется один раз, при переходе статуса в `DEFECT`, вместо `CELL_PROCESSED` (атрибуты: `cell_id`, `batch_id`, `model_id`, `measurements`, `out_of_tolerance` — показатели фрагмента вне допуска, код → значение) |
