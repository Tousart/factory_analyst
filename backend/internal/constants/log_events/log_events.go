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
	models.EventTypeSuccess:       pb.EventType_EVENT_TYPE_SUCCESS,
	models.EventTypeClientError:   pb.EventType_EVENT_TYPE_CLIENT_ERROR,
	models.EventTypeServiceError:  pb.EventType_EVENT_TYPE_SERVICE_ERROR,
	models.EventTypeConsumerError: pb.EventType_EVENT_TYPE_CONSUMER_ERROR,
	models.EventTypeCellProcessed: pb.EventType_EVENT_TYPE_CELL_PROCESSED,
	models.EventTypeCellDefect:    pb.EventType_EVENT_TYPE_CELL_DEFECT,
}

// EventTypeProtoToModel - тип события из БД по типу из прото.
var EventTypeProtoToModel = map[pb.EventType]models.EventType{
	pb.EventType_EVENT_TYPE_SUCCESS:        models.EventTypeSuccess,
	pb.EventType_EVENT_TYPE_CLIENT_ERROR:   models.EventTypeClientError,
	pb.EventType_EVENT_TYPE_SERVICE_ERROR:  models.EventTypeServiceError,
	pb.EventType_EVENT_TYPE_CONSUMER_ERROR: models.EventTypeConsumerError,
	pb.EventType_EVENT_TYPE_CELL_PROCESSED: models.EventTypeCellProcessed,
	pb.EventType_EVENT_TYPE_CELL_DEFECT:    models.EventTypeCellDefect,
}
