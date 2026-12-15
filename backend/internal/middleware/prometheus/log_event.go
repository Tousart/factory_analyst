package prometheus

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	clogevents "github.com/tousart/factory_analyst/internal/constants/log_events"
	"github.com/tousart/factory_analyst/internal/models"
)

// eventsTotal - число событий журнала по типу с момента запуска сервиса.
// По нему считаются правила алертов Prometheus, например рост CELL_DEFECT за окно.
var eventsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "factory_analyst_events_total",
	Help: "Number of log events by type.",
}, []string{"event_type"})

type LogEventService interface {
	// LogEvent пишет событие eventType с текстом message в журнал; kvs - пары ключ-значение: "cell_id", 42, "error", err.
	LogEvent(ctx context.Context, level models.EventLevel, eventType models.EventType, message string, kvs ...any)
}

// LogEventMiddleware - обёртка над журналом событий: пишет событие в журнал и считает его в метрике eventsTotal.
type LogEventMiddleware struct {
	next LogEventService
}

// NewLogEventMiddleware создаёт обёртку и заводит счётчики всех типов событий с нулём.
// Иначе ряд появится только при первом событии, сразу с ненулевым значением,
// и increase() в правиле алерта не засчитает этот первый прирост.
func NewLogEventMiddleware(next LogEventService) *LogEventMiddleware {
	for eventType := range clogevents.EventTypeModelToProto {
		eventsTotal.WithLabelValues(string(eventType))
	}

	return &LogEventMiddleware{next: next}
}

func (m *LogEventMiddleware) LogEvent(ctx context.Context, level models.EventLevel, eventType models.EventType, message string, kvs ...any) {
	m.next.LogEvent(ctx, level, eventType, message, kvs...)
	eventsTotal.WithLabelValues(string(eventType)).Inc()
}
