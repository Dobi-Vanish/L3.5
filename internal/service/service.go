package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"L3.5/internal/models"
	"L3.5/internal/repository"
	"github.com/google/uuid"
	"github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/dbpg/pgx-driver/transaction"
	"github.com/wb-go/wbf/logger"
)

type BookingService struct {
	repo   *repository.PostgresRepository
	logger logger.Logger
	txMan  transaction.Manager
}

func NewBookingService(repo *repository.PostgresRepository, log logger.Logger, txMan transaction.Manager) *BookingService {
	return &BookingService{repo: repo, logger: log, txMan: txMan}
}

func (s *BookingService) CreateEvent(ctx context.Context, req models.CreateEventRequest) (*models.Event, error) {
	if err := validateEventDate(req.Date); err != nil {
		return nil, err
	}
	event := &models.Event{
		ID:                uuid.New(),
		Name:              req.Name,
		Date:              req.Date,
		TotalSeats:        req.TotalSeats,
		BookingTTLMinutes: req.BookingTTLMinutes,
		CreatedAt:         time.Now(),
	}
	err := s.repo.CreateEvent(ctx, nil, event)
	if err != nil {
		s.logger.Ctx(ctx).Error("failed to create event", "error", err)
		return nil, err
	}
	return event, nil
}

func (s *BookingService) BookEvent(ctx context.Context, eventID uuid.UUID, req models.BookRequest) (*models.Booking, error) {
	var booking *models.Booking
	err := s.txMan.ExecuteInTransaction(ctx, "book_event", func(tx pgxdriver.QueryExecuter) error {
		event, err := s.repo.GetEvent(ctx, tx, eventID)
		if err != nil {
			return err
		}
		if event == nil {
			return errors.New("event not found")
		}
		if event.Date.Before(time.Now()) {
			return errors.New("event has already started, booking is closed")
		}
		usedSeats, err := s.repo.SumActiveSeats(ctx, tx, eventID)
		if err != nil {
			return err
		}
		if usedSeats+req.Seats > event.TotalSeats {
			return fmt.Errorf("only %d seats available, but requested %d", event.TotalSeats-usedSeats, req.Seats)
		}
		expiresAt := time.Now().Add(time.Duration(event.BookingTTLMinutes) * time.Minute)
		booking = &models.Booking{
			ID:           uuid.New(),
			EventID:      eventID,
			CustomerName: req.CustomerName,
			Seats:        req.Seats,
			Status:       "pending",
			CreatedAt:    time.Now(),
			ExpiresAt:    &expiresAt,
		}
		return s.repo.CreateBooking(ctx, tx, booking)
	})
	if err != nil {
		s.logger.Ctx(ctx).Error("booking failed", "error", err, "event_id", eventID)
		return nil, err
	}
	return booking, nil
}

func (s *BookingService) ConfirmBooking(ctx context.Context, eventID, bookingID uuid.UUID) error {
	err := s.txMan.ExecuteInTransaction(ctx, "confirm_booking", func(tx pgxdriver.QueryExecuter) error {
		booking, err := s.repo.GetBooking(ctx, tx, bookingID)
		if err != nil {
			return err
		}
		if booking == nil {
			return errors.New("booking not found")
		}
		if booking.EventID != eventID {
			return errors.New("booking does not belong to this event")
		}
		if booking.Status != "pending" {
			return fmt.Errorf("booking cannot be confirmed (status: %s)", booking.Status)
		}
		event, err := s.repo.GetEvent(ctx, tx, eventID)
		if err != nil {
			return err
		}
		if event == nil {
			return errors.New("event not found")
		}
		if booking.ExpiresAt != nil && booking.ExpiresAt.Before(time.Now()) {
			return errors.New("booking has expired and cannot be confirmed")
		}
		return s.repo.UpdateBookingStatus(ctx, tx, bookingID, "confirmed")
	})
	if err != nil {
		s.logger.Ctx(ctx).Error("confirmation failed", "error", err, "booking_id", bookingID)
	}
	return err
}

func (s *BookingService) GetEvent(ctx context.Context, id uuid.UUID) (*models.Event, error) {
	event, err := s.repo.GetEvent(ctx, nil, id)
	if err != nil {
		s.logger.Ctx(ctx).Error("failed to get event", "error", err, "event_id", id)
		return nil, err
	}
	return event, nil
}

func (s *BookingService) ListEvents(ctx context.Context) ([]models.Event, error) {
	events, err := s.repo.ListEvents(ctx, nil)
	if err != nil {
		s.logger.Ctx(ctx).Error("failed to list events", "error", err)
		return nil, err
	}
	return events, nil
}

func (s *BookingService) GetBookings(ctx context.Context, eventID uuid.UUID) ([]models.Booking, error) {
	bookings, err := s.repo.GetBookingsByEvent(ctx, nil, eventID)
	if err != nil {
		s.logger.Ctx(ctx).Error("failed to get bookings", "error", err, "event_id", eventID)
		return nil, err
	}
	return bookings, nil
}

func (s *BookingService) CancelBookings(ctx context.Context) error {
	err := s.repo.CancelBookings(ctx, nil)
	if err != nil {
		s.logger.Ctx(ctx).Error("failed to cancel expired bookings", "error", err)
	}
	return err
}

func (s *BookingService) UpdateEvent(ctx context.Context, id uuid.UUID, req models.UpdateEventRequest) (*models.Event, error) {
	if err := validateEventDate(*req.Date); err != nil {
		return nil, err
	}
	event, err := s.repo.GetEvent(ctx, nil, id)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, errors.New("event not found")
	}
	if req.Name != nil {
		event.Name = *req.Name
	}
	if req.Date != nil {
		event.Date = *req.Date
	}
	if req.TotalSeats != nil {
		if *req.TotalSeats < 1 {
			return nil, errors.New("total seats must be at least 1")
		}
		event.TotalSeats = *req.TotalSeats
	}
	if req.BookingTTLMinutes != nil {
		if *req.BookingTTLMinutes < 1 {
			return nil, errors.New("booking TTL must be at least 1 minute")
		}
		event.BookingTTLMinutes = *req.BookingTTLMinutes
	}
	err = s.repo.UpdateEvent(ctx, nil, event)
	if err != nil {
		s.logger.Ctx(ctx).Error("failed to update event", "error", err, "event_id", id)
		return nil, err
	}
	return event, nil
}

func (s *BookingService) DeleteEvent(ctx context.Context, id uuid.UUID) error {
	err := s.repo.DeleteEvent(ctx, nil, id)
	if err != nil {
		s.logger.Ctx(ctx).Error("failed to delete event", "error", err, "event_id", id)
	}
	return err
}

func (s *BookingService) CancelBooking(ctx context.Context, eventID, bookingID uuid.UUID) error {
	return s.txMan.ExecuteInTransaction(ctx, "cancel_booking", func(tx pgxdriver.QueryExecuter) error {
		booking, err := s.repo.GetBooking(ctx, tx, bookingID)
		if err != nil {
			return err
		}
		if booking == nil {
			return errors.New("booking not found")
		}
		if booking.EventID != eventID {
			return errors.New("booking does not belong to this event")
		}
		if booking.Status != "pending" {
			return fmt.Errorf("cannot cancel booking with status %s", booking.Status)
		}
		return s.repo.CancelBooking(ctx, tx, bookingID)
	})
}

func (s *BookingService) CancelSpecificBooking(ctx context.Context, bookingID uuid.UUID) error {
	booking, err := s.repo.GetBooking(ctx, nil, bookingID)
	if err != nil {
		return fmt.Errorf("failed to get booking: %w", err)
	}
	if booking == nil {
		return errors.New("booking not found")
	}
	return s.repo.UpdateBookingStatus(ctx, nil, bookingID, "cancelled")
}

func validateEventDate(date time.Time) error {
	if date.Before(time.Now().Add(-time.Minute)) {
		return errors.New("event date cannot be in the past")
	}
	return nil
}
