package log_event

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tousart/factory_analyst/internal/constants/log_events"
	"github.com/tousart/factory_analyst/internal/models"
	pb "github.com/tousart/factory_analyst/pkg/api/log_events"
)

// defaultLimit - сколько событий отдаётся, если limit в запросе не задан.
const defaultLimit = 100

// GetLogEventsV1 возвращает порцию событий журнала по фильтрам, от новых к старым,
// и курсор следующей порции (пустой, если событий больше нет).
func (s *Service) GetLogEventsV1(ctx context.Context, req *pb.GetLogEventsV1Request) (*pb.GetLogEventsV1Response, error) {
	filter, err := logEventFilter(req)
	if err != nil {
		return nil, err
	}

	limit := filter.Limit
	// Лишнее событие показывает, есть ли следующая порция.
	filter.Limit++

	events, err := s.logEventRepo.GetLogEvents(ctx, filter)
	if err != nil {
		return nil, err
	}

	resp := &pb.GetLogEventsV1Response{}

	if len(events) > limit {
		events = events[:limit]
		last := events[len(events)-1]
		resp.NextCursor = encodeCursor(models.LogEventCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	resp.Events = make([]*pb.LogEvent, 0, len(events))
	for _, e := range events {
		pbEvent, err := logEventToProto(e)
		if err != nil {
			return nil, err
		}
		resp.Events = append(resp.Events, pbEvent)
	}

	return resp, nil
}

// logEventFilter переводит запрос в фильтр журнала.
// Неизвестный уровень или тип события и некорректный курсор - ошибка InvalidArgument.
func logEventFilter(req *pb.GetLogEventsV1Request) (models.LogEventFilter, error) {
	filter := models.LogEventFilter{
		Message: req.Message,
		Limit:   defaultLimit,
	}

	if req.Limit != nil {
		filter.Limit = int(*req.Limit)
	}

	for _, l := range req.GetLevels() {
		level, ok := log_events.EventLevelProtoToModel[l]
		if !ok {
			return models.LogEventFilter{}, status.Errorf(codes.InvalidArgument, "unknown event level %s", l)
		}
		filter.Levels = append(filter.Levels, level)
	}

	for _, t := range req.GetEventTypes() {
		eventType, ok := log_events.EventTypeProtoToModel[t]
		if !ok {
			return models.LogEventFilter{}, status.Errorf(codes.InvalidArgument, "unknown event type %s", t)
		}
		filter.EventTypes = append(filter.EventTypes, eventType)
	}

	switch period := req.GetPeriod().(type) {
	case *pb.GetLogEventsV1Request_Range:
		if from := period.Range.GetFrom(); from != nil {
			filter.From = new(from.AsTime())
		}
		if to := period.Range.GetTo(); to != nil {
			filter.To = new(to.AsTime())
		}
	case *pb.GetLogEventsV1Request_LastSeconds:
		filter.From = new(time.Now().UTC().Add(-time.Duration(period.LastSeconds) * time.Second))
	}

	if req.Cursor != nil {
		c, err := decodeCursor(*req.Cursor)
		if err != nil {
			return models.LogEventFilter{}, err
		}
		filter.Cursor = &c
	}

	return filter, nil
}

// logEventToProto переводит событие журнала в ответ ручки.
func logEventToProto(e models.LogEvent) (*pb.LogEvent, error) {
	attributes, err := structpb.NewStruct(e.Attributes)
	if err != nil {
		return nil, fmt.Errorf("log event %d attributes: %w", e.ID, err)
	}

	return &pb.LogEvent{
		Id:         e.ID,
		CreatedAt:  timestamppb.New(e.CreatedAt),
		Level:      log_events.EventLevelModelToProto[e.Level],
		EventType:  log_events.EventTypeModelToProto[e.EventType],
		Message:    e.Message,
		Attributes: attributes,
	}, nil
}
