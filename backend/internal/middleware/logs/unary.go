package logs

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/tousart/factory_analyst/internal/models"
)

type LogEventService interface {
	// LogEvent пишет событие eventType с текстом message в журнал; kvs - пары ключ-значение: "cell_id", 42, "error", err.
	LogEvent(ctx context.Context, level models.EventLevel, eventType models.EventType, message string, kvs ...any)
}

// UnaryServerInterceptor пишет каждый вызов gRPC-ручки в журнал событий:
// успешный - SUCCESS (INFO), ошибка клиента - CLIENT_ERROR (WARNING), остальные ошибки - SERVICE_ERROR (ERROR).
func UnaryServerInterceptor(logEventSrv LogEventService) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()

		resp, err := handler(ctx, req)

		code := status.Code(err)
		kvs := []any{
			"method", info.FullMethod,
			"code", code.String(),
			"duration", time.Since(start),
		}

		switch {
		case err == nil:
			logEventSrv.LogEvent(ctx, models.EventLevelInfo, models.EventTypeSuccess, fmt.Sprintf("grpc request handled: %s", info.FullMethod), kvs...)
		case isClientError(code):
			logEventSrv.LogEvent(ctx, models.EventLevelWarning, models.EventTypeClientError, fmt.Sprintf("grpc request failed: %s", info.FullMethod), append(kvs, "error", err)...)
		default:
			logEventSrv.LogEvent(ctx, models.EventLevelError, models.EventTypeServiceError, fmt.Sprintf("grpc request failed: %s", info.FullMethod), append(kvs, "error", err)...)
		}

		return resp, err
	}
}

// isClientError - ошибка вызвана запросом клиента, а не сбоем сервиса:
// код соответствует HTTP-статусу ниже 500 (по таблице grpc-gateway).
func isClientError(code codes.Code) bool {
	return runtime.HTTPStatusFromCode(code) < http.StatusInternalServerError
}
