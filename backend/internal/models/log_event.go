package models

import "time"

// LogEvent - запись журнала событий.
type LogEvent struct {
	// ID - заполняется только при чтении из БД.
	ID        int64      `db:"id"`
	CreatedAt time.Time  `db:"created_at"`
	Level     EventLevel `db:"event_level"`
	// EventType - тип события, по нему правила алертов считают события.
	EventType EventType `db:"event_type"`
	// Message - текст события для человека.
	Message string `db:"message"`
	// Attributes - пары ключ-значение события, в БД хранятся в jsonb.
	Attributes map[string]any `db:"attributes"`
}

// EventLevel - уровень записи в журнале событий.
type EventLevel string

const (
	EventLevelInfo    EventLevel = "INFO"
	EventLevelWarning EventLevel = "WARNING"
	EventLevelError   EventLevel = "ERROR"
)

// EventType - тип события журнала (log_events.event_type). По нему считается метрика событий для правил алертов Prometheus.
type EventType string

const (
	// EventTypeSuccess - штатное событие: вызов ручки завершился успешно, консюмер запущен или остановлен.
	EventTypeSuccess EventType = "SUCCESS"
	// EventTypeClientError - ошибка по вине клиента: некорректный запрос к ручке или некорректное сообщение из Kafka.
	EventTypeClientError EventType = "CLIENT_ERROR"
	// EventTypeServiceError - сбой сервиса при вызове ручки.
	EventTypeServiceError EventType = "SERVICE_ERROR"
	// EventTypeConsumerError - сбой сервиса при работе с Kafka: чтение топика, коммит офсетов, обработка сообщения.
	EventTypeConsumerError EventType = "CONSUMER_ERROR"

	// EventTypeCellProcessed - фрагмент ячейки обработан: показатели сохранены, статус пересчитан.
	EventTypeCellProcessed EventType = "CELL_PROCESSED"
	// EventTypeCellDefect - ячейка стала браком: показатель фрагмента вне допуска.
	EventTypeCellDefect EventType = "CELL_DEFECT"
)

// LogEventFilter - фильтр выборки журнала событий. Пустое поле - без фильтра.
type LogEventFilter struct {
	// Message - точное совпадение текста события.
	Message    *string
	Levels     []EventLevel
	EventTypes []EventType
	// From, To - границы времени события, включительно.
	From *time.Time
	To   *time.Time
	// Cursor - позиция, после которой (в порядке от новых к старым) читаются события.
	Cursor *LogEventCursor
	Limit  int
}

// LogEventDeleteFilter - какие события журнала удалить. Пустое поле - без фильтра.
type LogEventDeleteFilter struct {
	Levels []EventLevel
	// From, To - границы времени события, включительно.
	From *time.Time
	To   *time.Time
}

// LogEventCursor - позиция события в журнале при чтении от новых к старым.
type LogEventCursor struct {
	CreatedAt time.Time
	ID        int64
}
