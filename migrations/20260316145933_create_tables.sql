-- +goose Up
CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    date TIMESTAMPTZ NOT NULL,
    total_seats INT NOT NULL,
    booking_ttl_minutes INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS bookings (
    id UUID PRIMARY KEY,
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    customer_name TEXT NOT NULL,
    seats INT NOT NULL DEFAULT 1 CHECK (seats > 0),
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    CHECK (status IN ('pending', 'confirmed', 'cancelled'))
);

CREATE INDEX idx_bookings_event_id ON bookings(event_id);
CREATE INDEX idx_bookings_status_expires ON bookings(status, expires_at) WHERE status = 'pending';
-- +goose StatementBegin
SELECT 'up SQL query';
-- +goose StatementEnd

-- +goose Down
DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS events;
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
