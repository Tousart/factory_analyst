package admin

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	pb "github.com/tousart/factory_analyst/pkg/api/admin"
)

func (t *Transport) AddCellV1(ctx context.Context, req *pb.AddCellV1Request) (*emptypb.Empty, error) {
	if err := t.analystSrv.AddCellV1(ctx, req.GetCellData()); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
