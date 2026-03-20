package handler

import (
	"batuhan/internal/model"
	"batuhan/internal/service"

	"github.com/gofiber/fiber/v2"
)

type EventHandler struct {
	service *service.EventService
}

func NewEventHandler(service *service.EventService) *EventHandler {
	return &EventHandler{service: service}
}

func (h *EventHandler) IngestOne(c *fiber.Ctx) error {
	var req model.EventRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid JSON: " + err.Error(),
		})
	}

	if err := h.service.Enqueue(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"status": "accepted",
	})
}

func (h *EventHandler) IngestBulk(c *fiber.Ctx) error {
	var payload bulkPayload

	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid JSON: " + err.Error(),
		})
	}

	switch {
	case len(payload.Events) == 0:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Events sequence can't be empty.",
		})
	case len(payload.Events) > 1000:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "A maximum of 1.000 events can be sent in a single request.",
		})
	}

	enqueued, errs := h.service.EnqueueBulk(payload.Events)

	status := fiber.StatusAccepted
	if enqueued == 0 {
		status = fiber.StatusBadRequest
	}

	return c.Status(status).JSON(bulkResponse{
		Accepted: enqueued,
		Rejected: len(errs),
		Errors:   errs,
	})
}

type bulkPayload struct {
	Events []model.EventRequest `json:"events"`
}

type bulkResponse struct {
	Accepted int                     `json:"accepted"`
	Rejected int                     `json:"rejected"`
	Errors   []service.BulkItemError `json:"errors,omitempty"`
}
