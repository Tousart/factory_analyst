package analyst

import (
	"context"
	"log"

	"google.golang.org/protobuf/types/known/emptypb"

	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

func (t *Transport) AddCellV1(ctx context.Context, req *pb.AddCellV1Request) (*emptypb.Empty, error) {
	if err := t.analystSrv.AddCellV1(ctx, req.GetCellData()); err != nil {
		log.Printf("failed to call AddCellV1: %v", err)
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
