package log_events

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/tousart/factory_analyst/pkg/api/log_events"
)

// validateTimeRange проверяет границы диапазона времени: каждая корректна, начало не позже конца.
// Незаданный диапазон и незаданные границы допустимы.
func validateTimeRange(r *pb.TimeRange) error {
	from, to := r.GetFrom(), r.GetTo()
	if from != nil && from.CheckValid() != nil {
		return status.Error(codes.InvalidArgument, "invalid range.from")
	}
	if to != nil && to.CheckValid() != nil {
		return status.Error(codes.InvalidArgument, "invalid range.to")
	}
	if from != nil && to != nil && from.AsTime().After(to.AsTime()) {
		return status.Error(codes.InvalidArgument, "range.from is after range.to")
	}

	return nil
}
