package models

import "time"

// LogEvent - запись журнала событий.
type LogEvent struct {
	CreatedAt time.Time
	Level     EventLevel
	// EventType - тип события, по нему правила алертов считают события.
	EventType EventType
	// Attributes - пары ключ-значение события, в БД хранятся в jsonb.
	Attributes map[string]any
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

	// EventTypeMessageRejected - некорректное сообщение с данными ячейки отброшено.
	EventTypeMessageRejected EventType = "MESSAGE_REJECTED"
	// EventTypeCellProcessingFailed - фрагмент ячейки не обработан из-за сбоя (например, ошибки БД).
	EventTypeCellProcessingFailed EventType = "CELL_PROCESSING_FAILED"
)
