package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrEventTypeExists reports that an event type with the same slug already exists.
var ErrEventTypeExists = errors.New("event type already exists")

// CreateEventType inserts an owner-defined event type and maps unique slug
// violations to ErrEventTypeExists.
func CreateEventType(
	ctx context.Context,
	pool *pgxpool.Pool,
	id string,
	title string,
	description string,
	durationMinutes int32,
) error {
	_, err := pool.Exec(ctx, `
		INSERT INTO event_types (id, title, description, duration_minutes)
		VALUES ($1, $2, $3, $4)`,
		id, title, description, durationMinutes,
	)
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrEventTypeExists
	}
	return fmt.Errorf("insert event type: %w", err)
}
