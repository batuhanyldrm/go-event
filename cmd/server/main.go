package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"batuhan/internal/api"
	"batuhan/internal/config"
	"batuhan/internal/repository/postgres"
	"batuhan/internal/service"
)

func main() {
	cfg := config.Load()

	pool, err := postgres.NewPool(cfg)
	if err != nil {
		log.Fatalf("[main] Couldn't connect to the database.: %v", err)
	}
	defer pool.Close()
	log.Println("[main] Database connection successfully.")

	if err := postgres.Migrate(pool); err != nil {
		log.Fatalf("[main] migration unsuccessful: %v", err)
	}
	log.Println("[main] diagram updated")

	eventRepository := postgres.NewEventRepository(pool)
	metricsRepository := postgres.NewMetricsRepository(pool)

	eventService := service.NewEventService(eventRepository, cfg)
	metricsService := service.NewMetricsService(metricsRepository)

	bgCtx, bgCancel := context.WithCancel(context.Background())
	defer bgCancel()
	go eventService.StartBatchWriter(bgCtx)
	log.Println("[main] batch writer started")

	app := api.NewApp(eventService, metricsService)

	go func() {
		log.Printf("[main] server listening: %s", cfg.ServerAddr)
		if err := app.Listen(cfg.ServerAddr); err != nil {
			log.Fatalf("[main] server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("[main] shutdown signal received")

	if err := app.ShutdownWithTimeout(30 * time.Second); err != nil {
		log.Printf("[main] fiber closed error: %v", err)
	}

	bgCancel()
	time.Sleep(600 * time.Millisecond)

	log.Println("[main] Graceful shutdown")
}
