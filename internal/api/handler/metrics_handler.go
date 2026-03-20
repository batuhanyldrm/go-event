package handler

import (
	"batuhan/internal/service"

	"github.com/gofiber/fiber/v2"
)

type MetricsHandler struct {
	service *service.MetricsService
}

func NewMetricsHandler(service *service.MetricsService) *MetricsHandler {
	return &MetricsHandler{service: service}
}

func (h *MetricsHandler) GetMetrics(c *fiber.Ctx) error {
	params := service.MetricsParams{
		EventName: c.Query("event_name"),
		From:      c.Query("from"),
		To:        c.Query("to"),
		Channel:   c.Query("channel"),
		GroupBy:   c.Query("group_by"),
	}

	resp, err := h.service.Query(c.Context(), params)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(resp)
}
