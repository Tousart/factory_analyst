package analyst

import (
	"context"
	"log"

	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

func (t *Transport) GetCellStatusV1(ctx context.Context, req *pb.GetCellStatusV1Request) (*pb.GetCellStatusV1Response, error) {
	resp, err := t.analystSrv.GetCellStatusV1(ctx, req)
	if err != nil {
		log.Printf("failed to call GetCellStatusV1: %v", err)
		return nil, err
	}

	return resp, nil
}
