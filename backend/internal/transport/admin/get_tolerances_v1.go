package admin

import (
	"context"

	pb "github.com/tousart/factory_analyst/pkg/api/admin"
)

func (t *Transport) GetTolerancesV1(ctx context.Context, req *pb.GetTolerancesV1Request) (*pb.GetTolerancesV1Response, error) {
	resp, err := t.adminSrv.GetTolerancesV1(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}
