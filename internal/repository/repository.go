package repository

import (
	"context"
	"errors"
	"fmt"

	"L3.5/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/wb-go/wbf/dbpg/pgx-driver"
	"github.com/wb-go/wbf/logger"
)

type PostgresRepository struct {
	db     *pgxdriver.Postgres
	logger logger.Logger
}

func New(dsn string, log logger.Logger) (*PostgresRepository, error) {
	db, err := pgxdriver.New(dsn, log, pgxdriver.MaxPoolSize(25))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}
	return &PostgresRepository{db: db, logger: log}, nil
}

func (r *PostgresRepository) DB() *pgxdriver.Postgres {
	return r.db
}

func (r *PostgresRepository) Close() error {
	r.db.Close()
	return nil
}

func (r *PostgresRepository) withTx(tx pgxdriver.QueryExecuter) pgxdriver.QueryExecuter {
	if tx != nil {
		return tx
	}
	return r.db
}

func (r *PostgresRepository) CreateEvent(ctx context.Context, tx pgxdriver.QueryExecuter, event *models.Event) error {
	db := r.withTx(tx)
	query := r.db.Insert("events").
		Columns("id", "name", "date", "total_seats", "booking_ttl_minutes", "created_at").
		Values(event.ID, event.Name, event.Date, event.TotalSeats, event.BookingTTLMinutes, event.CreatedAt)
	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, sql, args...)
	return err
}

func (r *PostgresRepository) GetEvent(ctx context.Context, tx pgxdriver.QueryExecuter, id uuid.UUID) (*models.Event, error) {
	db := r.withTx(tx)
	query := r.db.Select("id", "name", "date", "total_seats", "booking_ttl_minutes", "created_at").
		From("events").
		Where("id = ?", id)
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	row := db.QueryRow(ctx, sql, args...)
	var event models.Event
	err = row.Scan(&event.ID, &event.Name, &event.Date, &event.TotalSeats, &event.BookingTTLMinutes, &event.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &event, nil
}

func (r *PostgresRepository) ListEvents(ctx context.Context, tx pgxdriver.QueryExecuter) ([]models.Event, error) {
	db := r.withTx(tx)
	query := r.db.Select("id", "name", "date", "total_seats", "booking_ttl_minutes", "created_at").
		From("events").
		OrderBy("date ASC")
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []models.Event
	for rows.Next() {
		var e models.Event
		if err := rows.Scan(&e.ID, &e.Name, &e.Date, &e.TotalSeats, &e.BookingTTLMinutes, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *PostgresRepository) CreateBooking(ctx context.Context, tx pgxdriver.QueryExecuter, booking *models.Booking) error {
	db := r.withTx(tx)
	query := r.db.Insert("bookings").
		Columns("id", "event_id", "customer_name", "seats", "status", "created_at", "expires_at").
		Values(booking.ID, booking.EventID, booking.CustomerName, booking.Seats, booking.Status, booking.CreatedAt, booking.ExpiresAt)
	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, sql, args...)
	return err
}

func (r *PostgresRepository) GetBooking(ctx context.Context, tx pgxdriver.QueryExecuter, id uuid.UUID) (*models.Booking, error) {
	db := r.withTx(tx)
	query := r.db.Select("id", "event_id", "customer_name", "seats", "status", "created_at", "expires_at").
		From("bookings").
		Where("id = ?", id)
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	row := db.QueryRow(ctx, sql, args...)
	var b models.Booking
	err = row.Scan(&b.ID, &b.EventID, &b.CustomerName, &b.Seats, &b.Status, &b.CreatedAt, &b.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &b, nil
}

func (r *PostgresRepository) SumActiveSeats(ctx context.Context, tx pgxdriver.QueryExecuter, eventID uuid.UUID) (int, error) {
	db := r.withTx(tx)
	query := r.db.Select("COALESCE(SUM(seats), 0)").
		From("bookings").
		Where("event_id = ? AND status IN ('pending', 'confirmed')", eventID)
	sql, args, err := query.ToSql()
	if err != nil {
		return 0, err
	}
	row := db.QueryRow(ctx, sql, args...)
	var sum int
	err = row.Scan(&sum)
	return sum, err
}

func (r *PostgresRepository) UpdateBookingStatus(ctx context.Context, tx pgxdriver.QueryExecuter, id uuid.UUID, status string) error {
	db := r.withTx(tx)
	query := r.db.Update("bookings").
		Set("status", status).
		Where("id = ?", id)
	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, sql, args...)
	return err
}

func (r *PostgresRepository) CountActiveBookings(ctx context.Context, tx pgxdriver.QueryExecuter, eventID uuid.UUID) (int, error) {
	db := r.withTx(tx)
	query := r.db.Select("COUNT(*)").
		From("bookings").
		Where("event_id = ? AND status IN ('pending', 'confirmed')", eventID)
	sql, args, err := query.ToSql()
	if err != nil {
		return 0, err
	}
	row := db.QueryRow(ctx, sql, args...)
	var count int
	err = row.Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *PostgresRepository) GetBookingsByEvent(ctx context.Context, tx pgxdriver.QueryExecuter, eventID uuid.UUID) ([]models.Booking, error) {
	db := r.withTx(tx)
	query := r.db.Select("id", "event_id", "customer_name", "seats", "status", "created_at", "expires_at").
		From("bookings").
		Where("event_id = ?", eventID).
		OrderBy("created_at DESC")
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var bookings []models.Booking
	for rows.Next() {
		var b models.Booking
		if err := rows.Scan(&b.ID, &b.EventID, &b.CustomerName, &b.Seats, &b.Status, &b.CreatedAt, &b.ExpiresAt); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, rows.Err()
}

func (r *PostgresRepository) CancelBookings(ctx context.Context, tx pgxdriver.QueryExecuter) error {
	db := r.withTx(tx)
	query := r.db.Update("bookings").
		Set("status", "cancelled").
		Where("status = 'pending' AND expires_at < NOW()")
	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, sql, args...)
	return err
}

func (r *PostgresRepository) UpdateEvent(ctx context.Context, tx pgxdriver.QueryExecuter, event *models.Event) error {
	db := r.withTx(tx)
	query := r.db.Update("events").
		Set("name", event.Name).
		Set("date", event.Date).
		Set("total_seats", event.TotalSeats).
		Set("booking_ttl_minutes", event.BookingTTLMinutes).
		Where("id = ?", event.ID)
	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, sql, args...)
	return err
}

func (r *PostgresRepository) DeleteEvent(ctx context.Context, tx pgxdriver.QueryExecuter, id uuid.UUID) error {
	db := r.withTx(tx)
	query := r.db.Delete("events").Where("id = ?", id)
	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, sql, args...)
	return err
}

func (r *PostgresRepository) CancelBooking(ctx context.Context, tx pgxdriver.QueryExecuter, bookingID uuid.UUID) error {
	db := r.withTx(tx)
	query := r.db.Update("bookings").
		Set("status", "cancelled").
		Where("id = ? AND status = 'pending'", bookingID)
	sql, args, err := query.ToSql()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, sql, args...)
	return err
}
