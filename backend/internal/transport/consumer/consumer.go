package consumer

import (
	"context"
	"log"

	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/protobuf/proto"

	"github.com/tousart/factory_analyst/pkg/api/sensors"
)

// Consumer читает топик данных датчиков и передаёт фрагменты ячеек в сервис аналитики.
type Consumer struct {
	client     *kgo.Client
	analystSrv AnalystService
}

type AnalystService interface {
	AddCellV1(ctx context.Context, data *sensors.CellData) error
}

func NewConsumer(client *kgo.Client, analystSrv AnalystService) *Consumer {
	return &Consumer{
		client:     client,
		analystSrv: analystSrv,
	}
}

// Run читает сообщения до отмены ctx. Каждое сообщение обрабатывается один раз:
// при любой ошибке она пишется в лог, а офсет всё равно коммитится.
func (c *Consumer) Run(ctx context.Context) {
	log.Println("Kafka consumer started")

	for {
		fetches := c.client.PollFetches(ctx)
		if ctx.Err() != nil || fetches.IsClientClosed() {
			log.Println("Kafka consumer stopped")
			return
		}

		fetches.EachError(func(topic string, partition int32, err error) {
			log.Printf("kafka fetch %s[%d]: %v", topic, partition, err)
		})

		fetches.EachRecord(func(record *kgo.Record) {
			c.handleCellData(ctx, record)
		})

		if err := c.client.CommitUncommittedOffsets(ctx); err != nil {
			log.Println("kafka commit offsets:", err)
		}
	}
}

// handleCellData декодирует сообщение с фрагментом данных ячейки и обрабатывает его.
func (c *Consumer) handleCellData(ctx context.Context, record *kgo.Record) {
	var data sensors.CellData
	if err := proto.Unmarshal(record.Value, &data); err != nil {
		log.Printf("kafka %s[%d]@%d: decode cell data: %v", record.Topic, record.Partition, record.Offset, err)
		return
	}

	if err := c.analystSrv.AddCellV1(ctx, &data); err != nil {
		log.Printf("kafka %s[%d]@%d: add cell %d: %v",
			record.Topic, record.Partition, record.Offset, data.GetCellId(), err)
	}
}
