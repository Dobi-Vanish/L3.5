package models

import (
	"github.com/google/uuid"
	"time"
)

type Event struct {
	ID                uuid.UUID `json:"id" db:"id"`
	Name              string    `json:"name" db:"name"`
	Date              time.Time `json:"date" db:"date"`
	TotalSeats        int       `json:"total_seats" db:"total_seats"`
	BookingTTLMinutes int       `json:"booking_ttl_minutes" db:"booking_ttl_minutes"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

type Booking struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	EventID      uuid.UUID  `json:"event_id" db:"event_id"`
	CustomerName string     `json:"customer_name" db:"customer_name"`
	Seats        int        `json:"seats" db:"seats"`
	Status       string     `json:"status" db:"status"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty" db:"expires_at"`
}

type CreateEventRequest struct {
	Name              string    `json:"name" binding:"required"`
	Date              time.Time `json:"date" binding:"required"`
	TotalSeats        int       `json:"total_seats" binding:"required,min=1"`
	BookingTTLMinutes int       `json:"booking_ttl_minutes" binding:"required,min=1"`
}

type BookRequest struct {
	CustomerName string `json:"customer_name" binding:"required"`
	Seats        int    `json:"seats" binding:"required,min=1"`
}

type ConfirmRequest struct {
	BookingID string `json:"booking_id" binding:"required,uuid"`
}

type UpdateEventRequest struct {
	Name              *string    `json:"name,omitempty"`
	Date              *time.Time `json:"date,omitempty"`
	TotalSeats        *int       `json:"total_seats,omitempty"`
	BookingTTLMinutes *int       `json:"booking_ttl_minutes,omitempty"`
}
