// Типы контрактов сервиса в JSON-представлении grpc-gateway:
// поля в camelCase, int64 приходит строкой, enum — по имени значения.

// analyst.CellStatus
export type CellStatus =
  | 'CELL_STATUS_UNSPECIFIED'
  | 'CELL_STATUS_NOT_ENOUGH_DATA'
  | 'CELL_STATUS_DEFECT'
  | 'CELL_STATUS_STANDARD'

// sensors.CellType
export type CellType = 'CELL_TYPE_UNSPECIFIED' | 'CELL_TYPE_CYLINDRICAL' | 'CELL_TYPE_POUCH'

// sensors.ParameterCode
export type ParameterCode =
  | 'PARAMETER_CODE_UNSPECIFIED'
  | 'PARAMETER_CODE_DIAMETER_MM'
  | 'PARAMETER_CODE_HEIGHT_MM'
  | 'PARAMETER_CODE_LENGTH_MM'
  | 'PARAMETER_CODE_WIDTH_MM'
  | 'PARAMETER_CODE_THICKNESS_MM'
  | 'PARAMETER_CODE_MASS_G'
  | 'PARAMETER_CODE_CELL_TEMPERATURE_C'
  | 'PARAMETER_CODE_OCV_V'
  | 'PARAMETER_CODE_ACIR_MOHM'

// sensors.Measurement
export interface Measurement {
  code: ParameterCode
  value: number
}

// sensors.CellData
export interface CellData {
  cellId: string
  batchId: string
  modelId: string
  type: CellType
  sendTime: string
  measurements: Measurement[]
}

// analyst.GetCellStatusV1Response
export interface GetCellStatusV1Response {
  status?: CellStatus
}

// admin.GetTolerancesV1Response.Model.Tolerance
export interface Tolerance {
  code: ParameterCode
  // Название и единица показателя из справочника parameters.
  name: string
  unit: string
  // Не задано — границы нет.
  minValue?: number
  maxValue?: number
}

// admin.GetTolerancesV1Response.Model
export interface ModelTolerances {
  id: string
  // Название модели из справочника cell_models.
  name: string
  tolerances?: Tolerance[]
}

// admin.GetTolerancesV1Response
export interface GetTolerancesV1Response {
  models?: ModelTolerances[]
}

// log_events.EventLevel
export type EventLevel =
  | 'EVENT_LEVEL_UNSPECIFIED'
  | 'EVENT_LEVEL_INFO'
  | 'EVENT_LEVEL_WARNING'
  | 'EVENT_LEVEL_ERROR'

// log_events.EventType
export type EventType =
  | 'EVENT_TYPE_UNSPECIFIED'
  | 'EVENT_TYPE_SUCCESS'
  | 'EVENT_TYPE_CLIENT_ERROR'
  | 'EVENT_TYPE_SERVICE_ERROR'
  | 'EVENT_TYPE_CONSUMER_ERROR'
  | 'EVENT_TYPE_CELL_PROCESSED'
  | 'EVENT_TYPE_CELL_DEFECT'

// log_events.LogEvent
export interface LogEvent {
  id: string
  // Время в RFC 3339 (UTC).
  createdAt: string
  level?: EventLevel
  eventType?: EventType
  message?: string
  // Пары ключ-значение события (cell_id, error...).
  attributes?: Record<string, unknown>
}

// Период log_events.GetLogEventsV1Request: последние N секунд, диапазон или без ограничения.
export type LogPeriod =
  | { kind: 'last'; seconds: number }
  | { kind: 'range'; from?: string; to?: string }
  | { kind: 'all' }

// log_events.GetLogEventsV1Request. Незаданное поле не передаётся.
export interface GetLogEventsV1Request {
  message?: string
  levels: EventLevel[]
  eventTypes: EventType[]
  period: LogPeriod
  limit?: number
  cursor?: string
}

// log_events.GetLogEventsV1Response
export interface GetLogEventsV1Response {
  events?: LogEvent[]
  // Пусто — событий больше нет.
  nextCursor?: string
}

// log_events.TimeRange: границы в RFC 3339, включительно. Незаданная граница не передаётся.
export interface TimeRange {
  from?: string
  to?: string
}

// log_events.DeleteLogEventsV1Request
export interface DeleteLogEventsV1Request {
  // Пусто — все уровни.
  levels: EventLevel[]
  // Не задан — за всё время.
  range?: TimeRange
}
