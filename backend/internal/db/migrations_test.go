package db

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
)

const (
	migrationTestDBName = "calendar_migration_test"

	seedIntroUUID        = "11111111-1111-4111-8111-111111111111"
	seedConsultationUUID = "22222222-2222-4222-8222-222222222222"
	seedDeepSessionUUID  = "33333333-3333-4333-8333-333333333333"
	customEventTypeUUID  = "44444444-4444-4444-8444-444444444444"
)

func replaceMigrationDatabase(rawURL, dbName string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		panic(err)
	}
	u.Path = "/" + dbName
	return u.String()
}

func setupMigrationTestDB(t *testing.T) *sql.DB {
	t.Helper()
	baseURL := os.Getenv("DATABASE_URL")
	if baseURL == "" {
		t.Skip("DATABASE_URL is not set; run tests through `mise run check`")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	adminURL := replaceMigrationDatabase(baseURL, "postgres")
	admin, err := sql.Open("pgx", adminURL)
	if err != nil {
		t.Fatalf("open admin database: %v", err)
	}
	if _, err := admin.ExecContext(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", migrationTestDBName)); err != nil {
		_ = admin.Close()
		t.Fatalf("drop migration test database: %v", err)
	}
	if _, err := admin.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %s", migrationTestDBName)); err != nil {
		_ = admin.Close()
		t.Fatalf("create migration test database: %v", err)
	}

	testDB, err := sql.Open("pgx", replaceMigrationDatabase(baseURL, migrationTestDBName))
	if err != nil {
		_ = admin.Close()
		t.Fatalf("open migration test database: %v", err)
	}

	t.Cleanup(func() {
		_ = testDB.Close()
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		_, _ = admin.ExecContext(cleanupCtx, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", migrationTestDBName))
		_ = admin.Close()
	})
	return testDB
}

func TestSlugMigrationPreservesDataAndSupportsRollback(t *testing.T) {
	sqlDB := setupMigrationTestDB(t)
	ctx := context.Background()

	goose.SetBaseFS(migrations)
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatalf("set goose dialect: %v", err)
	}
	if err := goose.UpToContext(ctx, sqlDB, "migrations", 2); err != nil {
		t.Fatalf("apply migrations up to old UUID schema: %v", err)
	}

	bookingID := uuid.NewString()
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO event_types (id, title, description, duration_minutes)
		VALUES ($1::uuid, 'Пользовательский тип', 'Описание', 45)`, customEventTypeUUID); err != nil {
		t.Fatalf("insert custom UUID event type: %v", err)
	}
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO bookings (id, event_type_id, start_at, end_at, guest_name, guest_contact)
		VALUES ($1::uuid, $2::uuid, '2030-01-01T09:00:00Z', '2030-01-01T09:45:00Z', 'Анна', 'anna@example.com')`,
		bookingID, customEventTypeUUID); err != nil {
		t.Fatalf("insert booking for custom UUID event type: %v", err)
	}

	if err := goose.UpToContext(ctx, sqlDB, "migrations", 3); err != nil {
		t.Fatalf("apply slug migration: %v", err)
	}

	wantEventTypes := map[string]int{
		"intro":                       30,
		"consultation":                60,
		"deep-session":                90,
		"type-" + customEventTypeUUID: 45,
	}
	rows, err := sqlDB.QueryContext(ctx, `SELECT id, duration_minutes FROM event_types`)
	if err != nil {
		t.Fatalf("query migrated event types: %v", err)
	}
	gotEventTypes := map[string]int{}
	for rows.Next() {
		var id string
		var duration int
		if err := rows.Scan(&id, &duration); err != nil {
			_ = rows.Close()
			t.Fatalf("scan migrated event type: %v", err)
		}
		gotEventTypes[id] = duration
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close migrated event types rows: %v", err)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate migrated event types: %v", err)
	}
	if !reflect.DeepEqual(gotEventTypes, wantEventTypes) {
		t.Fatalf("migrated event types = %v, want %v", gotEventTypes, wantEventTypes)
	}

	var gotBookingID, gotEventTypeID string
	if err := sqlDB.QueryRowContext(ctx, `
		SELECT id::text, event_type_id FROM bookings WHERE id = $1::uuid`, bookingID,
	).Scan(&gotBookingID, &gotEventTypeID); err != nil {
		t.Fatalf("query migrated booking: %v", err)
	}
	if gotBookingID != bookingID || gotEventTypeID != "type-"+customEventTypeUUID {
		t.Fatalf("migrated booking = id %s, eventTypeId %s", gotBookingID, gotEventTypeID)
	}

	var oldSeedCount int
	if err := sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM event_types WHERE id = $1`, seedIntroUUID).Scan(&oldSeedCount); err != nil {
		t.Fatalf("count old seed UUIDs: %v", err)
	}
	if oldSeedCount != 0 {
		t.Fatalf("old seed UUID still exists: count = %d", oldSeedCount)
	}

	if err := goose.DownToContext(ctx, sqlDB, "migrations", 2); err != nil {
		t.Fatalf("roll back slug migration: %v", err)
	}

	var restoredID string
	if err := sqlDB.QueryRowContext(ctx, `
		SELECT event_type_id::text FROM bookings WHERE id = $1::uuid`, bookingID,
	).Scan(&restoredID); err != nil {
		t.Fatalf("query rolled back booking: %v", err)
	}
	if restoredID != customEventTypeUUID {
		t.Fatalf("rolled back booking eventTypeId = %s, want %s", restoredID, customEventTypeUUID)
	}
	for _, seedID := range []string{seedIntroUUID, seedConsultationUUID, seedDeepSessionUUID} {
		var count int
		if err := sqlDB.QueryRowContext(ctx, `SELECT count(*) FROM event_types WHERE id = $1::uuid`, seedID).Scan(&count); err != nil {
			t.Fatalf("count restored seed %s: %v", seedID, err)
		}
		if count != 1 {
			t.Fatalf("restored seed %s count = %d, want 1", seedID, count)
		}
	}

	if err := goose.UpToContext(ctx, sqlDB, "migrations", 3); err != nil {
		t.Fatalf("reapply slug migration: %v", err)
	}

	invalidSlugs := []string{
		"",
		"Intro",
		"my type",
		"my_type",
		"-leading",
		"trailing-",
		"double--dash",
		strings.Repeat("a", 65),
		"привет",
	}
	for _, slug := range invalidSlugs {
		if _, err := sqlDB.ExecContext(ctx, `
			INSERT INTO event_types (id, title, description, duration_minutes)
			VALUES ($1, 'Тест', 'Описание', 30)`, slug); err == nil {
			t.Errorf("insert invalid slug %q succeeded, want constraint violation", slug)
		}
	}

	validSlugs := []string{"a", strings.Repeat("b", 64), "deep-session-2"}
	for _, slug := range validSlugs {
		if _, err := sqlDB.ExecContext(ctx, `
			INSERT INTO event_types (id, title, description, duration_minutes)
			VALUES ($1, 'Тест', 'Описание', 30)`, slug); err != nil {
			t.Errorf("insert valid slug %q: %v", slug, err)
		}
	}

	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO bookings (id, event_type_id, start_at, end_at, guest_name, guest_contact)
		VALUES ($1::uuid, 'missing-type', '2030-01-02T09:00:00Z', '2030-01-02T09:30:00Z', 'Борис', 'boris@example.com')`,
		uuid.NewString()); err == nil {
		t.Error("booking with unknown event type slug succeeded, want foreign key violation")
	}
}
