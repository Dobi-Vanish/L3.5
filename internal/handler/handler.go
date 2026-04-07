package handler

import (
	"net/http"
	"time"

	"L3.5/internal/logger"
	"L3.5/internal/models"
	"L3.5/internal/service"
	"github.com/google/uuid"
	"github.com/wb-go/wbf/ginext"
)

type Handler struct {
	service *service.BookingService
	logger  logger.Logger
}

func NewHandler(s *service.BookingService, log logger.Logger) *Handler {
	return &Handler{service: s, logger: log}
}

func (h *Handler) RegisterRoutes(router *ginext.Engine) {
	api := router.Group("/api")
	{
		api.POST("/events", h.createEvent)
		api.POST("/events/:id/book", h.bookEvent)
		api.PUT("/events/:id", h.updateEvent)
		api.DELETE("/events/:id", h.deleteEvent)
		api.POST("/events/:id/confirm", h.confirmBooking)
		api.POST("/events/:id/cancel", h.cancelBooking)
		api.GET("/events/:id", h.getEvent)
		api.GET("/events", h.listEvents)
		api.POST("/bookings/:bookingId/cancel", h.cancelSpecificBooking)
	}

	router.GET("/", h.indexPage)
	router.GET("/events/:id", h.eventPage)

	router.GET("/admin", h.adminIndexPage)
	router.GET("/admin/events/:id", h.adminEventPage)
	router.GET("/admin/events/new", h.createEventPage)
	router.GET("/admin/events/:id/edit", h.editEventPage)

}

func (h *Handler) createEvent(c *ginext.Context) {
	var req models.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}
	event, err := h.service.CreateEvent(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, event)
}

func (h *Handler) bookEvent(c *ginext.Context) {
	idStr := c.Param("id")
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid event id"})
		return
	}
	var req models.BookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}
	booking, err := h.service.BookEvent(c.Request.Context(), eventID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, booking)
}

func (h *Handler) confirmBooking(c *ginext.Context) {
	idStr := c.Param("id")
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid event id"})
		return
	}
	var req models.ConfirmRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}
	bookingID, err := uuid.Parse(req.BookingID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid booking id"})
		return
	}
	if err := h.service.ConfirmBooking(c.Request.Context(), eventID, bookingID); err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ginext.H{"status": "confirmed"})
}

func (h *Handler) getEvent(c *ginext.Context) {
	idStr := c.Param("id")
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid event id"})
		return
	}
	event, err := h.service.GetEvent(c.Request.Context(), eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}
	if event == nil {
		c.JSON(http.StatusNotFound, ginext.H{"error": "event not found"})
		return
	}
	c.JSON(http.StatusOK, event)
}

func (h *Handler) listEvents(c *ginext.Context) {
	events, err := h.service.ListEvents(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, events)
}

func (h *Handler) indexPage(c *ginext.Context) {
	events, err := h.service.ListEvents(c.Request.Context())
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", ginext.H{"error": err.Error()})
		return
	}
	c.HTML(http.StatusOK, "index.html", ginext.H{
		"events": events,
	})
}

func (h *Handler) createEventPage(c *ginext.Context) {
	c.HTML(http.StatusOK, "create_event.html", ginext.H{
		"title": "Create Event",
	})
}

func (h *Handler) eventPage(c *ginext.Context) {
	idStr := c.Param("id")
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", ginext.H{"error": "invalid event id"})
		return
	}
	event, err := h.service.GetEvent(c.Request.Context(), eventID)
	if err != nil || event == nil {
		c.HTML(http.StatusNotFound, "error.html", ginext.H{"error": "event not found"})
		return
	}
	bookings, err := h.service.GetBookings(c.Request.Context(), eventID)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", ginext.H{"error": err.Error()})
		return
	}
	bookedSeats := 0
	for _, b := range bookings {
		if b.Status == "pending" || b.Status == "confirmed" {
			bookedSeats += b.Seats
		}
	}
	now := time.Now()
	bookingOpen := event.Date.After(now)
	available := event.TotalSeats - bookedSeats
	c.HTML(http.StatusOK, "event.html", ginext.H{
		"event":       event,
		"bookings":    bookings,
		"available":   available,
		"bookingOpen": bookingOpen,
	})
}

func (h *Handler) adminEventPage(c *ginext.Context) {
	idStr := c.Param("id")
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", ginext.H{"error": "invalid event id"})
		return
	}
	event, err := h.service.GetEvent(c.Request.Context(), eventID)
	if err != nil || event == nil {
		c.HTML(http.StatusNotFound, "error.html", ginext.H{"error": "event not found"})
		return
	}
	bookings, err := h.service.GetBookings(c.Request.Context(), eventID)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", ginext.H{"error": err.Error()})
		return
	}
	bookedSeats := 0
	for _, b := range bookings {
		if b.Status == "pending" || b.Status == "confirmed" {
			bookedSeats += b.Seats
		}
	}
	available := event.TotalSeats - bookedSeats
	c.HTML(http.StatusOK, "admin_event.html", ginext.H{
		"event":       event,
		"bookings":    bookings,
		"bookedSeats": bookedSeats,
		"available":   available,
	})
}

func (h *Handler) adminIndexPage(c *ginext.Context) {
	events, err := h.service.ListEvents(c.Request.Context())
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", ginext.H{"error": err.Error()})
		return
	}
	c.HTML(http.StatusOK, "admin_index.html", ginext.H{
		"events": events,
	})
}

func (h *Handler) updateEvent(c *ginext.Context) {
	idStr := c.Param("id")
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid event id"})
		return
	}
	var req models.UpdateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}
	event, err := h.service.UpdateEvent(c.Request.Context(), eventID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, event)
}

func (h *Handler) deleteEvent(c *ginext.Context) {
	idStr := c.Param("id")
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid event id"})
		return
	}
	if err := h.service.DeleteEvent(c.Request.Context(), eventID); err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ginext.H{"status": "deleted"})
}

func (h *Handler) cancelBooking(c *ginext.Context) {
	var req struct {
		BookingID string `json:"booking_id" binding:"required"`
		EventID   string `json:"event_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": err.Error()})
		return
	}
	bookingID, err := uuid.Parse(req.BookingID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid booking id"})
		return
	}
	eventID, err := uuid.Parse(req.EventID)
	if err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid event id"})
		return
	}
	if err := h.service.CancelBooking(c.Request.Context(), eventID, bookingID); err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ginext.H{"status": "cancelled"})
}

func (h *Handler) editEventPage(c *ginext.Context) {
	idStr := c.Param("id")
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		c.HTML(http.StatusBadRequest, "error.html", ginext.H{"error": "invalid event id"})
		return
	}
	event, err := h.service.GetEvent(c.Request.Context(), eventID)
	if err != nil || event == nil {
		c.HTML(http.StatusNotFound, "error.html", ginext.H{"error": "event not found"})
		return
	}
	c.HTML(http.StatusOK, "admin_edit_event.html", ginext.H{
		"event": event,
	})
}

func (h *Handler) cancelSpecificBooking(c *ginext.Context) {
	bookingIDStr := c.Param("bookingId")
	bookingID, err := uuid.Parse(bookingIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ginext.H{"error": "invalid booking id"})
		return
	}

	if err := h.service.CancelSpecificBooking(c.Request.Context(), bookingID); err != nil {
		c.JSON(http.StatusInternalServerError, ginext.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ginext.H{"status": "cancelled"})
}
