package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	grpcprom "github.com/grpc-ecosystem/go-grpc-middleware/providers/prometheus"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc"

	"github.com/tousart/factory_analyst/config"
	mlogs "github.com/tousart/factory_analyst/internal/middleware/logs"
	mprometheus "github.com/tousart/factory_analyst/internal/middleware/prometheus"
	radmincache "github.com/tousart/factory_analyst/internal/repository/admin/cache"
	radminpg "github.com/tousart/factory_analyst/internal/repository/admin/postgres"
	ranalystpg "github.com/tousart/factory_analyst/internal/repository/analyst/postgres"
	rlogeventspg "github.com/tousart/factory_analyst/internal/repository/log_events/postgres"
	sadmin "github.com/tousart/factory_analyst/internal/service/admin"
	sanalyst "github.com/tousart/factory_analyst/internal/service/analyst"
	slogevent "github.com/tousart/factory_analyst/internal/service/log_event"
	tadmin "github.com/tousart/factory_analyst/internal/transport/admin"
	tanalyst "github.com/tousart/factory_analyst/internal/transport/analyst"
	tconsumer "github.com/tousart/factory_analyst/internal/transport/consumer"
	tlogevents "github.com/tousart/factory_analyst/internal/transport/log_events"
	"github.com/tousart/factory_analyst/pkg/kafka"
	"github.com/tousart/factory_analyst/pkg/postgres"
	"github.com/tousart/factory_analyst/pkg/server"
)

type service struct {
	analystSrv *sanalyst.Service
	adminSrv   *sadmin.Service
	// logEventSrv журнал событий без метрик: чтение и удаление журнала.
	logEventSrv *slogevent.Service
	// metricLogEventSrv журнал событий со счётчиком событий для Prometheus: его получают все, кто пишет события.
	metricLogEventSrv *mprometheus.LogEventMiddleware
}

type repository struct {
	analystRepo   *ranalystpg.Repository
	adminRepo     *radminpg.Repository
	logEventsRepo *rlogeventspg.Repository
	// adminCache справочники в памяти.
	adminCache *radmincache.Cache
	// txManager транзакции PostgreSQL на несколько вызовов репозиториев.
	txManager *postgres.TxManager
}

type App struct {
	// Transports все gRPC-транспорты, регистрируемые на сервере.
	Transports []server.Service

	// Interceptors middleware gRPC-сервера, вызываются в порядке списка.
	Interceptors []grpc.UnaryServerInterceptor

	// GRPCMetrics метрики вызовов gRPC-ручек для Prometheus (RPS, ошибки, длительность).
	// После создания сервера на нём вызывается InitializeMetrics, чтобы ряды всех ручек появились с нулём.
	GRPCMetrics *grpcprom.ServerMetrics

	// Consumer консюмер топика данных датчиков.
	Consumer *tconsumer.Consumer

	// service все сервисные слои.
	service service

	// repository все слои репозитория.
	repository repository

	// connections все подключения ко внешним системам.
	connections Connections
}

// Connections хранит подключения ко внешним системам, общие для всех слоёв.
type Connections struct {
	Postgres *pgxpool.Pool
	// Kafka клиент, читающий топик данных датчиков.
	Kafka *kgo.Client
}

// NewApp подключается к внешним системам, собирает слои и прогревает кэш справочников.
func NewApp(ctx context.Context, cfg *config.Config) (*App, error) {
	app := &App{}

	if err := app.initConnections(ctx, cfg); err != nil {
		return nil, err
	}

	app.initRepository()
	app.initService()
	app.initTransport()
	app.initMiddleware()

	if err := app.service.adminSrv.Reload(ctx); err != nil {
		app.Close()
		return nil, fmt.Errorf("warm up reference cache: %w", err)
	}

	return app, nil
}

// Close закрывает все подключения приложения.
func (app *App) Close() {
	if app.connections.Kafka != nil {
		app.connections.Kafka.Close()
	}
	if app.connections.Postgres != nil {
		app.connections.Postgres.Close()
	}
}

func (app *App) initConnections(ctx context.Context, cfg *config.Config) error {
	pg, err := postgres.NewPool(ctx, cfg.PostgresDSN())
	if err != nil {
		return err
	}

	kafkaClient, err := kafka.NewConsumer(ctx, cfg.KafkaBrokers(), cfg.Kafka.CellDataTopic, cfg.Kafka.ConsumerGroup)
	if err != nil {
		pg.Close()
		return err
	}

	app.connections = Connections{
		Postgres: pg,
		Kafka:    kafkaClient,
	}

	return nil
}

func (app *App) initTransport() {
	app.Transports = []server.Service{
		tanalyst.NewTransport(app.service.analystSrv),
		tadmin.NewTransport(app.service.adminSrv, app.service.analystSrv),
		tlogevents.NewTransport(app.service.logEventSrv),
	}

	app.Consumer = tconsumer.NewConsumer(app.connections.Kafka, app.service.analystSrv, app.service.metricLogEventSrv)
}

func (app *App) initMiddleware() {
	app.GRPCMetrics = mprometheus.NewGRPCServerMetrics()

	// Метрики первыми: длительность вызова включает и запись в журнал.
	app.Interceptors = []grpc.UnaryServerInterceptor{
		app.GRPCMetrics.UnaryServerInterceptor(),
		mlogs.UnaryServerInterceptor(app.service.metricLogEventSrv),
	}
}

func (app *App) initService() {
	logEventSrv := slogevent.NewService(app.repository.logEventsRepo, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	metricLogEventSrv := mprometheus.NewLogEventMiddleware(logEventSrv)

	app.service = service{
		analystSrv:        sanalyst.NewService(app.repository.analystRepo, app.repository.adminCache, metricLogEventSrv, app.repository.txManager),
		adminSrv:          sadmin.NewService(app.repository.adminRepo, app.repository.adminCache, metricLogEventSrv),
		logEventSrv:       logEventSrv,
		metricLogEventSrv: metricLogEventSrv,
	}
}

func (app *App) initRepository() {
	app.repository = repository{
		analystRepo:   ranalystpg.NewRepository(app.connections.Postgres),
		adminRepo:     radminpg.NewRepository(app.connections.Postgres),
		logEventsRepo: rlogeventspg.NewRepository(app.connections.Postgres),
		adminCache:    radmincache.NewCache(),
		txManager:     postgres.NewTxManager(app.connections.Postgres),
	}
}
