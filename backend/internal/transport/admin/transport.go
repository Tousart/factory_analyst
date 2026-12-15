package admin

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"

	pb "github.com/tousart/factory_analyst/pkg/api/admin"
	"github.com/tousart/factory_analyst/pkg/api/sensors"
)

type Transport struct {
	pb.UnimplementedAdminServer

	adminSrv   AdminService
	analystSrv AnalystService
}

func NewTransport(
	adminSrv AdminService,
	analystSrv AnalystService,
) *Transport {
	return &Transport{
		adminSrv:   adminSrv,
		analystSrv: analystSrv,
	}
}

// Register регистрирует ручки справочников на переданном gRPC-сервере.
func (t *Transport) Register(s grpc.ServiceRegistrar) {
	pb.RegisterAdminServer(s, t)
}

// RegisterGateway регистрирует HTTP-ручки справочников на grpc-gateway.
func (t *Transport) RegisterGateway(ctx context.Context, mux *runtime.ServeMux, conn *grpc.ClientConn) error {
	return pb.RegisterAdminHandler(ctx, mux, conn)
}

type AdminService interface {
	Reload(ctx context.Context) error
	GetModelsV1(ctx context.Context, req *pb.GetModelsV1Request) (*pb.GetModelsV1Response, error)
	DeleteCellV1(ctx context.Context, req *pb.DeleteCellV1Request) error
}

type AnalystService interface {
	AddCellV1(ctx context.Context, data *sensors.CellData) error
}
