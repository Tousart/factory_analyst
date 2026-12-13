package log_event

import (
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/tousart/factory_analyst/internal/constants/log_events"
	"github.com/tousart/factory_analyst/internal/models"
	pb "github.com/tousart/factory_analyst/pkg/api/log_events"
)

// levelsFromProto переводит уровни событий из запроса. Неизвестный уровень - ошибка InvalidArgument.
func levelsFromProto(levels []pb.EventLevel) ([]models.EventLevel, error) {
	res := make([]models.EventLevel, 0, len(levels))
	for _, l := range levels {
		level, ok := log_events.EventLevelProtoToModel[l]
		if !ok {
			return nil, status.Errorf(codes.InvalidArgument, "unknown event level %s", l)
		}
		res = append(res, level)
	}

	return res, nil
}

// timeRangeFromProto возвращает границы диапазона времени; незаданная граница - nil.
func timeRangeFromProto(r *pb.TimeRange) (from, to *time.Time) {
	if f := r.GetFrom(); f != nil {
		from = new(f.AsTime())
	}
	if t := r.GetTo(); t != nil {
		to = new(t.AsTime())
	}

	return from, to
}
