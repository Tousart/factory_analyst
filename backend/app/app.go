package app

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tousart/factory_analyst/config"
	radmincache "github.com/tousart/factory_analyst/internal/repository/admin/cache"
	radminpg "github.com/tousart/factory_analyst/internal/repository/admin/postgres"
	ranalystpg "github.com/tousart/factory_analyst/internal/repository/analyst/postgres"
	sadmin "github.com/tousart/factory_analyst/internal/service/admin"
	sanalyst "github.com/tousart/factory_analyst/internal/service/analyst"
	tadmin "github.com/tousart/factory_analyst/internal/transport/admin"
	tanalyst "github.com/tousart/factory_analyst/internal/transport/analyst"
	"github.com/tousart/factory_analyst/pkg/postgres"
	"github.com/tousart/factory_analyst/pkg/server"
)

type service struct {
	analystSrv *sanalyst.Service
	adminSrv   *sadmin.Service
}

type repository struct {
	analystRepo *ranalystpg.Repository
	adminRepo   *radminpg.Repository
	// adminCache справочники в памяти.
	adminCache *radmincache.Cache
	// txManager транзакции PostgreSQL на несколько вызовов репозиториев.
	txManager *postgres.TxManager
}

type App struct {
	// Transports все gRPC-транспорты, регистрируемые на сервере.
	Transports []server.Service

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

	if err := app.service.adminSrv.Reload(ctx); err != nil {
		app.Close()
		return nil, fmt.Errorf("warm up reference cache: %w", err)
	}

	return app, nil
}

// Close закрывает все подключения приложения.
func (app *App) Close() {
	if app.connections.Postgres != nil {
		app.connections.Postgres.Close()
	}
}

func (app *App) initConnections(ctx context.Context, cfg *config.Config) error {
	pg, err := postgres.NewPool(ctx, cfg.PostgresDSN())
	if err != nil {
		return err
	}

	app.connections = Connections{
		Postgres: pg,
	}

	return nil
}

func (app *App) initTransport() {
	app.Transports = []server.Service{
		tanalyst.NewTransport(app.service.analystSrv),
		tadmin.NewTransport(app.service.adminSrv),
	}
}

func (app *App) initService() {
	adminSrv := sadmin.NewService(app.repository.adminRepo, app.repository.adminCache)

	app.service = service{
		analystSrv: sanalyst.NewService(app.repository.analystRepo, adminSrv, app.repository.txManager),
		adminSrv:   adminSrv,
	}
}

func (app *App) initRepository() {
	app.repository = repository{
		analystRepo: ranalystpg.NewRepository(app.connections.Postgres),
		adminRepo:   radminpg.NewRepository(app.connections.Postgres),
		adminCache:  radmincache.NewCache(),
		txManager:   postgres.NewTxManager(app.connections.Postgres),
	}
}
