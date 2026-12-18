-- +goose Up
CREATE TABLE event_types (
    id uuid PRIMARY KEY,
    title text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 1000),
    description text NOT NULL CHECK (char_length(description) BETWEEN 1 AND 1000),
    duration_minutes integer NOT NULL CHECK (duration_minutes BETWEEN 15 AND 540 AND duration_minutes % 15 = 0),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE bookings (
    id uuid PRIMARY KEY,
    event_type_id uuid NOT NULL REFERENCES event_types(id),
    start_at timestamptz NOT NULL,
    end_at timestamptz NOT NULL,
    guest_name text NOT NULL CHECK (char_length(guest_name) BETWEEN 1 AND 100),
    guest_contact text NOT NULL CHECK (char_length(guest_contact) BETWEEN 1 AND 200),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (end_at > start_at),
    during tstzrange GENERATED ALWAYS AS (tstzrange(start_at, end_at, '[)')) STORED,
    CONSTRAINT bookings_no_overlap EXCLUDE USING gist (during WITH &&)
);

CREATE INDEX bookings_start_at_idx ON bookings (start_at);

-- +goose Down
DROP INDEX IF EXISTS bookings_start_at_idx;
DROP TABLE IF EXISTS bookings;
DROP TABLE IF EXISTS event_types;
