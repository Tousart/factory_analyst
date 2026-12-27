package main

import (
	"context"
	"log"
	"os/signal"
	"sync"
	"syscall"

	"github.com/tousart/factory_analyst/app"
	"github.com/tousart/factory_analyst/config"
	"github.com/tousart/factory_analyst/pkg/server"
)

func main() {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Starting app in %s environment", cfg.Environment)

	a, err := app.NewApp(context.Background(), cfg)
	if err != nil {
		log.Fatal("Error initializing app: ", err)
	}
	defer a.Close()

	// Консюмер останавливается по сигналу или когда сервер завершился с ошибкой.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	var wg sync.WaitGroup
	wg.Go(func() {
		a.Consumer.Run(ctx)
	})

	srv := server.NewServer(
		cfg.Host(),
		cfg.GatewayHost(),
		a.Interceptors,
		a.Transports,
	)

	// Ряды метрик gRPC заводятся с нулём для всех ручек сервера,
	// иначе ряд появится только при первом вызове и rate() не засчитает этот прирост.
	a.GRPCMetrics.InitializeMetrics(srv)

	if err := srv.Run(); err != nil {
		log.Println("Error starting app: ", err)
	}

	// Дожидаемся консюмера до закрытия подключений (defer a.Close).
	stop()
	wg.Wait()
}
