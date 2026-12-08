package admin

import (
	"context"
	"log"

	pb "github.com/tousart/factory_analyst/pkg/api/admin"
)

func (t *Transport) GetTolerancesV1(ctx context.Context, req *pb.GetTolerancesV1Request) (*pb.GetTolerancesV1Response, error) {
	resp, err := t.adminSrv.GetTolerancesV1(ctx, req)
	if err != nil {
		log.Printf("failed to call GetTolerancesV1: %v", err)
		return nil, err
	}

	return resp, nil
}
