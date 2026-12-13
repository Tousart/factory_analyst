package admin

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"

	pb "github.com/tousart/factory_analyst/pkg/api/admin"
)

type Transport struct {
	pb.UnimplementedAdminServer

	adminSrv AdminService
}

func NewTransport(
	adminSrv AdminService,
) *Transport {
	return &Transport{
		adminSrv: adminSrv,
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
	GetTolerancesV1(ctx context.Context, req *pb.GetTolerancesV1Request) (*pb.GetTolerancesV1Response, error)
	GetModelsV1(ctx context.Context, req *pb.GetModelsV1Request) (*pb.GetModelsV1Response, error)
	DeleteCellV1(ctx context.Context, req *pb.DeleteCellV1Request) error
}
