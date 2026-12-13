package admin

import (
	"context"

	pb "github.com/tousart/factory_analyst/pkg/api/admin"
)

func (t *Transport) GetModelsV1(ctx context.Context, req *pb.GetModelsV1Request) (*pb.GetModelsV1Response, error) {
	return t.adminSrv.GetModelsV1(ctx, req)
}
