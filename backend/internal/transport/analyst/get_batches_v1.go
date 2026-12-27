package analyst

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

func (t *Transport) GetBatchesV1(ctx context.Context, req *pb.GetBatchesV1Request) (*pb.GetBatchesV1Response, error) {
	if err := validateGetBatchesV1(req); err != nil {
		return nil, err
	}

	return t.analystSrv.GetBatchesV1(ctx, req)
}

// validateGetBatchesV1 проверяет формат запроса: batch_id и limit.
func validateGetBatchesV1(req *pb.GetBatchesV1Request) error {
	if req.BatchId != nil && *req.BatchId <= 0 {
		return status.Error(codes.InvalidArgument, "batch_id must be positive")
	}

	if req.Limit != nil && (*req.Limit < 1 || *req.Limit > maxLimit) {
		return status.Errorf(codes.InvalidArgument, "limit must be between 1 and %d", maxLimit)
	}

	return nil
}
