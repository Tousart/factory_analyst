package analyst

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

// maxLimit - максимальное число ячеек или партий в одной порции.
const maxLimit = 1000

func (t *Transport) GetCellsV1(ctx context.Context, req *pb.GetCellsV1Request) (*pb.GetCellsV1Response, error) {
	if err := validateGetCellsV1(req); err != nil {
		return nil, err
	}

	return t.analystSrv.GetCellsV1(ctx, req)
}

// validateGetCellsV1 проверяет формат запроса: cell_id и limit.
func validateGetCellsV1(req *pb.GetCellsV1Request) error {
	if req.CellId != nil && *req.CellId <= 0 {
		return status.Error(codes.InvalidArgument, "cell_id must be positive")
	}

	if req.Limit != nil && (*req.Limit < 1 || *req.Limit > maxLimit) {
		return status.Errorf(codes.InvalidArgument, "limit must be between 1 and %d", maxLimit)
	}

	return nil
}
