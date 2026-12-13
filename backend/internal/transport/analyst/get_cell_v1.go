package analyst

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

func (t *Transport) GetCellV1(ctx context.Context, req *pb.GetCellV1Request) (*pb.GetCellV1Response, error) {
	if req.GetCellId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "cell_id must be positive")
	}

	return t.analystSrv.GetCellV1(ctx, req)
}
