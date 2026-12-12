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
	defer stop()

	var wg sync.WaitGroup
	wg.Go(func() {
		a.Consumer.Run(ctx)
	})

	if err := server.NewServer(
		cfg.Host(),
		cfg.GatewayHost(),
		a.Interceptors,
		a.Transports...,
	).Run(); err != nil {
		log.Println("Error starting app: ", err)
	}

	// Дожидаемся консюмера до закрытия подключений (defer a.Close).
	stop()
	wg.Wait()
}
