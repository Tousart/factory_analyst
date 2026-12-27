import type { AlertState, CellStatus, CellType, EventLevel, EventType } from './types'

// Подписи значений перечислений для интерфейса. Смысл значений — docs/DATA.md.
// Названия показателей и моделей сюда не входят: они приходят с бэкенда из справочников.

export const CELL_STATUS_LABELS: Record<CellStatus, { title: string; hint: string }> = {
  CELL_STATUS_STANDARD: {
    title: 'Стандарт',
    hint: 'Получены все контролируемые показатели модели, все в допуске.',
  },
  CELL_STATUS_DEFECT: {
    title: 'Брак',
    hint: 'Хотя бы один полученный показатель вне допуска.',
  },
  CELL_STATUS_NOT_ENOUGH_DATA: {
    title: 'Недостаточно данных',
    hint: 'Данные ещё копятся или не пришли. Ячейка идёт на повторный контроль.',
  },
  CELL_STATUS_UNSPECIFIED: {
    title: 'Не определён',
    hint: 'Сервис вернул пустой статус.',
  },
}

export const CELL_TYPE_LABELS: Record<Exclude<CellType, 'CELL_TYPE_UNSPECIFIED'>, string> = {
  CELL_TYPE_CYLINDRICAL: 'Цилиндрическая',
  CELL_TYPE_POUCH: 'Плоская (pouch)',
}

export const EVENT_LEVEL_LABELS: Record<EventLevel, string> = {
  EVENT_LEVEL_INFO: 'Инфо',
  EVENT_LEVEL_WARNING: 'Предупреждение',
  EVENT_LEVEL_ERROR: 'Ошибка',
  EVENT_LEVEL_UNSPECIFIED: 'Не определён',
}

export const EVENT_TYPE_LABELS: Record<EventType, string> = {
  EVENT_TYPE_SUCCESS: 'Успешно',
  EVENT_TYPE_CLIENT_ERROR: 'Ошибка клиента',
  EVENT_TYPE_SERVICE_ERROR: 'Ошибка сервиса',
  EVENT_TYPE_CONSUMER_ERROR: 'Ошибка консюмера',
  EVENT_TYPE_CELL_PROCESSED: 'Ячейка обработана',
  EVENT_TYPE_CELL_DEFECT: 'Брак ячейки',
  EVENT_TYPE_UNSPECIFIED: 'Неизвестный тип',
}

export const ALERT_STATE_LABELS: Record<AlertState, string> = {
  inactive: 'Норма',
  pending: 'Ожидает',
  firing: 'Сработал',
  unknown: 'Неизвестно',
}
