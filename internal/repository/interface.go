package repository

import (
	"L3.5/internal/models"
	"context"
	"github.com/google/uuid"
	"github.com/wb-go/wbf/dbpg/pgx-driver"
)

type Repository interface {
	CreateEvent(ctx context.Context, tx pgxdriver.QueryExecuter, event *models.Event) error
	GetEvent(ctx context.Context, tx pgxdriver.QueryExecuter, id uuid.UUID) (*models.Event, error)
	ListEvents(ctx context.Context, tx pgxdriver.QueryExecuter) ([]models.Event, error)

	CreateBooking(ctx context.Context, tx pgxdriver.QueryExecuter, booking *models.Booking) error
	GetBooking(ctx context.Context, tx pgxdriver.QueryExecuter, id uuid.UUID) (*models.Booking, error)
	UpdateBookingStatus(ctx context.Context, tx pgxdriver.QueryExecuter, id uuid.UUID, status string) error
	SumActiveSeats(ctx context.Context, tx pgxdriver.QueryExecuter, eventID uuid.UUID) (int, error)
	GetBookingsByEvent(ctx context.Context, tx pgxdriver.QueryExecuter, eventID uuid.UUID) ([]models.Booking, error)
	CancelBookings(ctx context.Context, tx pgxdriver.QueryExecuter) error
}
