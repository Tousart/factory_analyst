// test_producer — тестовый HTTP-сервис: принимает CellData в JSON и пишет его в топик данных датчиков.
//
// Запуск в составе стенда (контейнер test-producer, профиль test в docker-compose):
//
//	make fakerun
//
// Или на хосте (Kafka из docker-compose должна быть поднята):
//
//	cd test_producer && go run .
//
// Отправка:
//
//	curl -X POST localhost:8090/send -d '{"cellId":"1","batchId":"1","modelId":"1","type":"CELL_TYPE_CYLINDRICAL","measurements":[{"code":"PARAMETER_CODE_OCV_V","value":3.6}]}'
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tousart/factory_analyst/pkg/api/sensors"
)

// Значения флагов по умолчанию: Kafka из docker-compose, внешний listener.
const (
	defaultAddr    = "localhost:8090"
	defaultBrokers = "localhost:9094"
	defaultTopic   = "cell_data"
)

// Ручка отправки фрагмента данных ячейки.
const sendRoute = "POST /send"

// Разделитель адресов брокеров во флаге -brokers.
const brokersSeparator = ","

type config struct {
	addr    string
	brokers []string
	topic   string
}

func main() {
	cfg := parseFlags()

	client, err := newKafkaClient(cfg.brokers, cfg.topic)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	http.HandleFunc(sendRoute, sendHandler(client))

	log.Println("test_producer is listening on", cfg.addr)
	log.Fatal(http.ListenAndServe(cfg.addr, nil))
}

func parseFlags() config {
	addr := flag.String("addr", defaultAddr, "HTTP address")
	brokers := flag.String("brokers", defaultBrokers, "Kafka brokers, comma separated")
	topic := flag.String("topic", defaultTopic, "Kafka topic")
	flag.Parse()

	return config{
		addr:    *addr,
		brokers: strings.Split(*brokers, brokersSeparator),
		topic:   *topic,
	}
}

// newKafkaClient создаёт продюсера в топик и проверяет, что брокеры доступны.
func newKafkaClient(brokers []string, topic string) (*kgo.Client, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.DefaultProduceTopic(topic),
	)
	if err != nil {
		return nil, fmt.Errorf("kafka: %w", err)
	}

	if err := client.Ping(context.Background()); err != nil {
		client.Close()
		return nil, fmt.Errorf("kafka ping: %w", err)
	}

	return client, nil
}

// sendHandler принимает CellData в JSON и синхронно пишет его в топик.
func sendHandler(client *kgo.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := decodeCellData(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		record, err := newRecord(data)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if err := client.ProduceSync(r.Context(), record).FirstErr(); err != nil {
			http.Error(w, "produce: "+err.Error(), http.StatusBadGateway)
			return
		}

		log.Printf("sent cell %d to %s[%d]@%d", data.GetCellId(), record.Topic, record.Partition, record.Offset)
		fmt.Fprintf(w, "sent to %s[%d]@%d\n", record.Topic, record.Partition, record.Offset)
	}
}

// decodeCellData читает CellData из JSON. Время отправки можно не указывать: подставится текущее.
func decodeCellData(body io.Reader) (*sensors.CellData, error) {
	raw, err := io.ReadAll(body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	var data sensors.CellData
	if err := protojson.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}

	if data.GetSendTime() == nil {
		data.SendTime = timestamppb.Now()
	}

	return &data, nil
}

// newRecord кодирует CellData в protobuf. Ключ сообщения - cell_id:
// порядок сообщений гарантирован в пределах ячейки.
func newRecord(data *sensors.CellData) (*kgo.Record, error) {
	value, err := proto.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("encode proto: %w", err)
	}

	return &kgo.Record{
		Key:   []byte(strconv.FormatInt(data.GetCellId(), 10)),
		Value: value,
	}, nil
}
