package log_events

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	pb "github.com/tousart/factory_analyst/pkg/api/log_events"
)

func (t *Transport) DeleteLogEventsV1(ctx context.Context, req *pb.DeleteLogEventsV1Request) (*emptypb.Empty, error) {
	if err := validateTimeRange(req.GetRange()); err != nil {
		return nil, err
	}

	if err := t.logEventSrv.DeleteLogEventsV1(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
