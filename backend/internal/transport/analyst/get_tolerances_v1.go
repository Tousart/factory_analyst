package analyst

import (
	"context"

	pb "github.com/tousart/factory_analyst/pkg/api/analyst"
)

func (t *Transport) GetTolerancesV1(ctx context.Context, req *pb.GetTolerancesV1Request) (*pb.GetTolerancesV1Response, error) {
	return t.analystSrv.GetTolerancesV1(ctx, req)
}
