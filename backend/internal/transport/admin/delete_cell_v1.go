package admin

import (
	"context"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "github.com/tousart/factory_analyst/pkg/api/admin"
)

func (t *Transport) DeleteCellV1(ctx context.Context, req *pb.DeleteCellV1Request) (*emptypb.Empty, error) {
	if req.GetCellId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "cell_id is not set")
	}

	if err := t.adminSrv.DeleteCellV1(ctx, req); err != nil {
		log.Printf("failed to call DeleteCellV1: %v", err)
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
