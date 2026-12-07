package analyst

import (
	"context"
	"errors"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	sanalyst "github.com/tousart/factory_analyst/internal/service/analyst"
	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

func (t *Transport) AddCellV1(ctx context.Context, req *pb.AddCellV1Request) (*emptypb.Empty, error) {
	if err := t.analystSrv.AddCellV1(ctx, req.GetCellData()); err != nil {
		if errors.Is(err, sanalyst.ErrInvalidCellData) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}

		log.Printf("failed to call AddCellV1: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to save cell data: %v", err)
	}

	return &emptypb.Empty{}, nil
}
