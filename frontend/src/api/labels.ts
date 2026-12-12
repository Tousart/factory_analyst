import type { CellStatus, CellType, EventLevel, EventType } from './types'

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
  EVENT_TYPE_GRPC_REQUEST: 'gRPC-вызов',
  EVENT_TYPE_GRPC_REQUEST_FAILED: 'Ошибка gRPC-вызова',
  EVENT_TYPE_KAFKA_CONSUMER_STARTED: 'Консюмер Kafka запущен',
  EVENT_TYPE_KAFKA_CONSUMER_STOPPED: 'Консюмер Kafka остановлен',
  EVENT_TYPE_KAFKA_FETCH_FAILED: 'Ошибка чтения Kafka',
  EVENT_TYPE_KAFKA_COMMIT_FAILED: 'Ошибка коммита офсетов',
  EVENT_TYPE_MESSAGE_REJECTED: 'Сообщение отклонено',
  EVENT_TYPE_CELL_PROCESSING_FAILED: 'Сбой обработки ячейки',
  EVENT_TYPE_CELL_PROCESSED: 'Ячейка обработана',
  EVENT_TYPE_DEFECT_CELL: 'Брак ячейки',
  EVENT_TYPE_UNSPECIFIED: 'Неизвестный тип',
}
