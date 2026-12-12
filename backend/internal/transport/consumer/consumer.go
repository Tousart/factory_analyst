package consumer

import (
	"context"

	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/tousart/factory_analyst/internal/models"
	"github.com/tousart/factory_analyst/pkg/api/sensors"
)

// Consumer читает топик данных датчиков и передаёт фрагменты ячеек в сервис аналитики.
type Consumer struct {
	client      *kgo.Client
	analystSrv  AnalystService
	logEventSrv LogEventService
}

type AnalystService interface {
	AddCellV1(ctx context.Context, data *sensors.CellData) error
}

type LogEventService interface {
	// LogEvent пишет событие eventType с текстом message в журнал; kvs - пары ключ-значение: "cell_id", 42, "error", err.
	LogEvent(ctx context.Context, level models.EventLevel, eventType models.EventType, message string, kvs ...any)
}

func NewConsumer(client *kgo.Client, analystSrv AnalystService, logEventSrv LogEventService) *Consumer {
	return &Consumer{
		client:      client,
		analystSrv:  analystSrv,
		logEventSrv: logEventSrv,
	}
}

// Run читает сообщения до отмены ctx. Каждое сообщение обрабатывается один раз:
// при любой ошибке она пишется в журнал событий, а офсет всё равно коммитится.
func (c *Consumer) Run(ctx context.Context) {
	c.logEventSrv.LogEvent(ctx, models.EventLevelInfo, models.EventTypeKafkaConsumerStarted, "kafka consumer started")

	for {
		fetches := c.client.PollFetches(ctx)
		if ctx.Err() != nil || fetches.IsClientClosed() {
			c.logEventSrv.LogEvent(ctx, models.EventLevelInfo, models.EventTypeKafkaConsumerStopped, "kafka consumer stopped")
			return
		}

		fetches.EachError(func(topic string, partition int32, err error) {
			c.logEventSrv.LogEvent(ctx, models.EventLevelError, models.EventTypeKafkaFetchFailed, "failed to fetch from kafka",
				"topic", topic, "partition", partition, "error", err)
		})

		fetches.EachRecord(func(record *kgo.Record) {
			c.handleCellData(ctx, record)
		})

		if err := c.client.CommitUncommittedOffsets(ctx); err != nil {
			c.logEventSrv.LogEvent(ctx, models.EventLevelError, models.EventTypeKafkaCommitFailed, "failed to commit offsets", "error", err)
		}
	}
}

// handleCellData декодирует сообщение с фрагментом данных ячейки и обрабатывает его.
func (c *Consumer) handleCellData(ctx context.Context, record *kgo.Record) {
	var data sensors.CellData
	if err := proto.Unmarshal(record.Value, &data); err != nil {
		c.logEventSrv.LogEvent(ctx, models.EventLevelWarning, models.EventTypeMessageRejected, "failed to decode cell data",
			"topic", record.Topic, "partition", record.Partition, "offset", record.Offset,
			"error", err)
		return
	}

	if err := c.analystSrv.AddCellV1(ctx, &data); err != nil {
		kvs := []any{
			"topic", record.Topic, "partition", record.Partition, "offset", record.Offset,
			"cell_id", data.GetCellId(), "batch_id", data.GetBatchId(),
			"error", err,
		}

		// InvalidArgument - некорректный фрагмент, остальные ошибки - сбой обработки.
		if status.Code(err) == codes.InvalidArgument {
			c.logEventSrv.LogEvent(ctx, models.EventLevelWarning, models.EventTypeMessageRejected, "invalid cell data", kvs...)
			return
		}

		c.logEventSrv.LogEvent(ctx, models.EventLevelError, models.EventTypeCellProcessingFailed, "failed to process cell data", kvs...)
	}
}
