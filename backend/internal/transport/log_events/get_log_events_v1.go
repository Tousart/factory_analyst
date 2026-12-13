package log_events

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/tousart/factory_analyst/pkg/api/log_events"
)

// maxLimit - максимальное число событий в одной порции.
const maxLimit = 1000

func (t *Transport) GetLogEventsV1(ctx context.Context, req *pb.GetLogEventsV1Request) (*pb.GetLogEventsV1Response, error) {
	if err := validateGetLogEventsV1(req); err != nil {
		return nil, err
	}

	return t.logEventSrv.GetLogEventsV1(ctx, req)
}

// validateGetLogEventsV1 проверяет формат запроса: limit и период.
func validateGetLogEventsV1(req *pb.GetLogEventsV1Request) error {
	if req.Limit != nil && (*req.Limit < 1 || *req.Limit > maxLimit) {
		return status.Errorf(codes.InvalidArgument, "limit must be between 1 and %d", maxLimit)
	}

	switch period := req.GetPeriod().(type) {
	case *pb.GetLogEventsV1Request_LastSeconds:
		if period.LastSeconds <= 0 {
			return status.Error(codes.InvalidArgument, "last_seconds must be positive")
		}
	case *pb.GetLogEventsV1Request_Range:
		return validateTimeRange(period.Range)
	}

	return nil
}
