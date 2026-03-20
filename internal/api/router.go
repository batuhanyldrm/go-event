package api

import (
	"batuhan/internal/api/handler"
	"batuhan/internal/api/middleware"
	"batuhan/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func NewApp(eventService *service.EventService, metricsService *service.MetricsService) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		},
	})

	app.Use(recover.New())
	app.Use(middleware.RequestLogger())

	eventHandler := handler.NewEventHandler(eventService)
	metricsHandler := handler.NewMetricsHandler(metricsService)

	app.Post("/events", eventHandler.IngestOne)
	app.Post("/events/bulk", eventHandler.IngestBulk)

	app.Get("/metrics", metricsHandler.GetMetrics)

	return app
}
