package log_event

import (
	"context"
	"fmt"

	"github.com/tousart/factory_analyst/internal/models"
	pb "github.com/tousart/factory_analyst/pkg/api/log_events"
)

// DeleteLogEventsV1 удаляет события журнала по уровням и диапазону времени. Без фильтров - все события.
func (s *Service) DeleteLogEventsV1(ctx context.Context, req *pb.DeleteLogEventsV1Request) error {
	levels, err := levelsFromProto(req.GetLevels())
	if err != nil {
		return err
	}

	filter := models.LogEventDeleteFilter{Levels: levels}
	filter.From, filter.To = timeRangeFromProto(req.GetRange())

	if err := s.logEventRepo.DeleteLogEvents(ctx, filter); err != nil {
		return fmt.Errorf("delete log events: %w", err)
	}

	return nil
}
