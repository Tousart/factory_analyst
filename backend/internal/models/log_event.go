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

// EventType - тип события журнала (log_events.event_type). На него ссылаются правила алертов (alert_rules.event_type).
type EventType string

const (
	// EventTypeGRPCRequest - вызов gRPC-ручки завершился успешно.
	EventTypeGRPCRequest EventType = "GRPC_REQUEST"
	// EventTypeGRPCRequestFailed - вызов gRPC-ручки завершился ошибкой.
	EventTypeGRPCRequestFailed EventType = "GRPC_REQUEST_FAILED"

	// EventTypeKafkaConsumerStarted - консюмер топика данных датчиков запущен.
	EventTypeKafkaConsumerStarted EventType = "KAFKA_CONSUMER_STARTED"
	// EventTypeKafkaConsumerStopped - консюмер топика данных датчиков остановлен.
	EventTypeKafkaConsumerStopped EventType = "KAFKA_CONSUMER_STOPPED"
	// EventTypeKafkaFetchFailed - ошибка чтения топика.
	EventTypeKafkaFetchFailed EventType = "KAFKA_FETCH_FAILED"
	// EventTypeKafkaCommitFailed - ошибка коммита офсетов.
	EventTypeKafkaCommitFailed EventType = "KAFKA_COMMIT_FAILED"

	// EventTypeCellProcessed - фрагмент ячейки обработан: показатели сохранены, статус пересчитан.
	EventTypeCellProcessed EventType = "CELL_PROCESSED"
	// EventTypeDefectCell - ячейка стала браком: показатель фрагмента вне допуска.
	EventTypeDefectCell EventType = "DEFECT_CELL"

	// EventTypeMessageRejected - некорректное сообщение с данными ячейки отброшено.
	EventTypeMessageRejected EventType = "MESSAGE_REJECTED"
	// EventTypeCellProcessingFailed - фрагмент ячейки не обработан из-за сбоя (например, ошибки БД).
	EventTypeCellProcessingFailed EventType = "CELL_PROCESSING_FAILED"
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

// LogEventCursor - позиция события в журнале при чтении от новых к старым.
type LogEventCursor struct {
	CreatedAt time.Time
	ID        int64
}
