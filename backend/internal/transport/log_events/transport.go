package log_events

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"

	pb "github.com/tousart/factory_analyst/pkg/api/log_events"
)

type Transport struct {
	pb.UnimplementedLogEventsServer

	logEventSrv LogEventService
}

func NewTransport(
	logEventSrv LogEventService,
) *Transport {
	return &Transport{
		logEventSrv: logEventSrv,
	}
}

// Register регистрирует ручки журнала событий на переданном gRPC-сервере.
func (t *Transport) Register(s grpc.ServiceRegistrar) {
	pb.RegisterLogEventsServer(s, t)
}

// RegisterGateway регистрирует HTTP-ручки журнала событий на grpc-gateway.
func (t *Transport) RegisterGateway(ctx context.Context, mux *runtime.ServeMux, conn *grpc.ClientConn) error {
	return pb.RegisterLogEventsHandler(ctx, mux, conn)
}

type LogEventService interface {
	GetLogEventsV1(ctx context.Context, req *pb.GetLogEventsV1Request) (*pb.GetLogEventsV1Response, error)
	DeleteLogEventsV1(ctx context.Context, req *pb.DeleteLogEventsV1Request) error
}
