package prometheus

import (
	grpcprom "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/prometheus/client_golang/prometheus"
)

// NewGRPCServerMetrics создаёт и регистрирует метрики вызовов gRPC-ручек (метод RED):
//   - grpc_server_started_total{grpc_service, grpc_method} - начатые вызовы;
//   - grpc_server_handled_total{grpc_service, grpc_method, grpc_code} - завершённые вызовы по коду ответа,
//     RPS - rate() по нему;
//   - grpc_server_handling_seconds{grpc_service, grpc_method} - гистограмма длительности вызова.
//
// Запросы REST идут через grpc-gateway в gRPC-сервер, поэтому тоже попадают в эти метрики.
// Перехватчик - UnaryServerInterceptor(), ряды всех ручек с нулём заводит InitializeMetrics(server)
// после регистрации ручек на сервере.
func NewGRPCServerMetrics() *grpcprom.ServerMetrics {
	metrics := grpcprom.NewServerMetrics(grpcprom.WithServerHandlingTimeHistogram())
	prometheus.MustRegister(metrics)

	return metrics
}
