-- +goose Up
ALTER TABLE bookings DROP CONSTRAINT bookings_event_type_id_fkey;

ALTER TABLE event_types
    ALTER COLUMN id TYPE text USING id::text;
ALTER TABLE bookings
    ALTER COLUMN event_type_id TYPE text USING event_type_id::text;

UPDATE event_types
SET id = CASE id
    WHEN '11111111-1111-4111-8111-111111111111' THEN 'intro'
    WHEN '22222222-2222-4222-8222-222222222222' THEN 'consultation'
    WHEN '33333333-3333-4333-8333-333333333333' THEN 'deep-session'
    ELSE 'type-' || id
END;

UPDATE bookings
SET event_type_id = CASE event_type_id
    WHEN '11111111-1111-4111-8111-111111111111' THEN 'intro'
    WHEN '22222222-2222-4222-8222-222222222222' THEN 'consultation'
    WHEN '33333333-3333-4333-8333-333333333333' THEN 'deep-session'
    ELSE 'type-' || event_type_id
END;

ALTER TABLE event_types
    ADD CONSTRAINT event_types_id_slug_check
    CHECK (char_length(id) BETWEEN 1 AND 64 AND id ~ '^[a-z0-9]+(-[a-z0-9]+)*$');

ALTER TABLE bookings
    ADD CONSTRAINT bookings_event_type_id_fkey
    FOREIGN KEY (event_type_id) REFERENCES event_types(id);

-- +goose Down
ALTER TABLE bookings DROP CONSTRAINT bookings_event_type_id_fkey;

ALTER TABLE event_types DROP CONSTRAINT event_types_id_slug_check;

UPDATE event_types
SET id = CASE
    WHEN id = 'intro' THEN '11111111-1111-4111-8111-111111111111'
    WHEN id = 'consultation' THEN '22222222-2222-4222-8222-222222222222'
    WHEN id = 'deep-session' THEN '33333333-3333-4333-8333-333333333333'
    WHEN id ~ '^type-[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
        THEN substring(id FROM 6)
    ELSE id
END;

UPDATE bookings
SET event_type_id = CASE
    WHEN event_type_id = 'intro' THEN '11111111-1111-4111-8111-111111111111'
    WHEN event_type_id = 'consultation' THEN '22222222-2222-4222-8222-222222222222'
    WHEN event_type_id = 'deep-session' THEN '33333333-3333-4333-8333-333333333333'
    WHEN event_type_id ~ '^type-[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
        THEN substring(event_type_id FROM 6)
    ELSE event_type_id
END;

ALTER TABLE event_types
    ALTER COLUMN id TYPE uuid USING id::uuid;
ALTER TABLE bookings
    ALTER COLUMN event_type_id TYPE uuid USING event_type_id::uuid;

ALTER TABLE bookings
    ADD CONSTRAINT bookings_event_type_id_fkey
    FOREIGN KEY (event_type_id) REFERENCES event_types(id);
