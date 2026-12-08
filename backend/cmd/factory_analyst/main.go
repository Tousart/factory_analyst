package main

import (
	"context"
	"log"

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

	if err := server.NewServer(
		cfg.Host(),
		cfg.GatewayHost(),
		a.Transports...,
	).Run(); err != nil {
		log.Println("Error starting app: ", err)
	}
}
