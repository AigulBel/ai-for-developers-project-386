package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrSlotConflict reports that the requested interval overlaps an existing booking.
var ErrSlotConflict = errors.New("booking slot conflict")

const maxBookingInsertAttempts = 3

// CreateBooking inserts a booking. Concurrent inserts sharing lockKey are
// serialized with a transaction-scoped advisory lock, which avoids deadlocks
// between transactions checking the GiST exclusion constraint. A deadlock that
// still happens is retried a few times before giving up.
func CreateBooking(
	ctx context.Context,
	pool *pgxpool.Pool,
	id uuid.UUID,
	eventTypeID uuid.UUID,
	start time.Time,
	end time.Time,
	guestName string,
	guestContact string,
	lockKey string,
) (time.Time, error) {
	var lastErr error
	for attempt := 0; attempt < maxBookingInsertAttempts; attempt++ {
		createdAt, err := createBookingOnce(ctx, pool, id, eventTypeID, start, end, guestName, guestContact, lockKey)
		if err == nil {
			return createdAt, nil
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23P01":
				return time.Time{}, ErrSlotConflict
			case "40P01":
				lastErr = err
				continue
			}
		}
		return time.Time{}, err
	}
	return time.Time{}, fmt.Errorf("create booking after %d attempts: %w", maxBookingInsertAttempts, lastErr)
}

func createBookingOnce(
	ctx context.Context,
	pool *pgxpool.Pool,
	id uuid.UUID,
	eventTypeID uuid.UUID,
	start time.Time,
	end time.Time,
	guestName string,
	guestContact string,
	lockKey string,
) (time.Time, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return time.Time{}, fmt.Errorf("begin booking transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, lockKey); err != nil {
		return time.Time{}, fmt.Errorf("acquire booking lock: %w", err)
	}

	var createdAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO bookings (id, event_type_id, start_at, end_at, guest_name, guest_contact)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at`,
		id, eventTypeID, start, end, guestName, guestContact,
	).Scan(&createdAt)
	if err != nil {
		return time.Time{}, fmt.Errorf("insert booking: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return time.Time{}, fmt.Errorf("commit booking transaction: %w", err)
	}
	return createdAt, nil
}
