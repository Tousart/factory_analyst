package log_events

import (
	"github.com/tousart/factory_analyst/internal/models"
	pb "github.com/tousart/factory_analyst/pkg/api/log_events"
)

// EventLevelModelToProto - уровень события из прото по уровню из БД.
var EventLevelModelToProto = map[models.EventLevel]pb.EventLevel{
	models.EventLevelInfo:    pb.EventLevel_EVENT_LEVEL_INFO,
	models.EventLevelWarning: pb.EventLevel_EVENT_LEVEL_WARNING,
	models.EventLevelError:   pb.EventLevel_EVENT_LEVEL_ERROR,
}

// EventLevelProtoToModel - уровень события из БД по уровню из прото.
var EventLevelProtoToModel = map[pb.EventLevel]models.EventLevel{
	pb.EventLevel_EVENT_LEVEL_INFO:    models.EventLevelInfo,
	pb.EventLevel_EVENT_LEVEL_WARNING: models.EventLevelWarning,
	pb.EventLevel_EVENT_LEVEL_ERROR:   models.EventLevelError,
}

// EventTypeModelToProto - тип события из прото по типу из БД.
var EventTypeModelToProto = map[models.EventType]pb.EventType{
	models.EventTypeGRPCRequest:          pb.EventType_EVENT_TYPE_GRPC_REQUEST,
	models.EventTypeGRPCRequestFailed:    pb.EventType_EVENT_TYPE_GRPC_REQUEST_FAILED,
	models.EventTypeKafkaConsumerStarted: pb.EventType_EVENT_TYPE_KAFKA_CONSUMER_STARTED,
	models.EventTypeKafkaConsumerStopped: pb.EventType_EVENT_TYPE_KAFKA_CONSUMER_STOPPED,
	models.EventTypeKafkaFetchFailed:     pb.EventType_EVENT_TYPE_KAFKA_FETCH_FAILED,
	models.EventTypeKafkaCommitFailed:    pb.EventType_EVENT_TYPE_KAFKA_COMMIT_FAILED,
	models.EventTypeMessageRejected:      pb.EventType_EVENT_TYPE_MESSAGE_REJECTED,
	models.EventTypeCellProcessingFailed: pb.EventType_EVENT_TYPE_CELL_PROCESSING_FAILED,
	models.EventTypeCellProcessed:        pb.EventType_EVENT_TYPE_CELL_PROCESSED,
	models.EventTypeDefectCell:           pb.EventType_EVENT_TYPE_DEFECT_CELL,
}

// EventTypeProtoToModel - тип события из БД по типу из прото.
var EventTypeProtoToModel = map[pb.EventType]models.EventType{
	pb.EventType_EVENT_TYPE_GRPC_REQUEST:           models.EventTypeGRPCRequest,
	pb.EventType_EVENT_TYPE_GRPC_REQUEST_FAILED:    models.EventTypeGRPCRequestFailed,
	pb.EventType_EVENT_TYPE_KAFKA_CONSUMER_STARTED: models.EventTypeKafkaConsumerStarted,
	pb.EventType_EVENT_TYPE_KAFKA_CONSUMER_STOPPED: models.EventTypeKafkaConsumerStopped,
	pb.EventType_EVENT_TYPE_KAFKA_FETCH_FAILED:     models.EventTypeKafkaFetchFailed,
	pb.EventType_EVENT_TYPE_KAFKA_COMMIT_FAILED:    models.EventTypeKafkaCommitFailed,
	pb.EventType_EVENT_TYPE_MESSAGE_REJECTED:       models.EventTypeMessageRejected,
	pb.EventType_EVENT_TYPE_CELL_PROCESSING_FAILED: models.EventTypeCellProcessingFailed,
	pb.EventType_EVENT_TYPE_CELL_PROCESSED:         models.EventTypeCellProcessed,
	pb.EventType_EVENT_TYPE_DEFECT_CELL:            models.EventTypeDefectCell,
}
