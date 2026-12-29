package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"my-cal-app/backend/internal/api"
	"my-cal-app/backend/internal/db"
	"my-cal-app/backend/internal/policy"
	"my-cal-app/backend/internal/server"
)

const (
	testDBName = "calendar_test"

	seedIntroID      = "intro"
	seedConsultID    = "consultation"
	seedDeepTalkID   = "deep-session"
	unknownSlug      = "unknown-type"
	oldSeedIntroUUID = "11111111-1111-4111-8111-111111111111"
	problemMimeType  = "application/problem+json"
)

func replaceDatabaseName(rawURL, dbName string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		panic(err)
	}
	u.Path = "/" + dbName
	return u.String()
}

func dropTestDB(t *testing.T, adminURL string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Logf("cleanup connect: %v", err)
		return
	}
	defer func() { _ = conn.Close(ctx) }()
	if _, err := conn.Exec(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", testDBName)); err != nil {
		t.Logf("drop test database: %v", err)
	}
}

func setupTestDB(t *testing.T) (*pgxpool.Pool, string) {
	t.Helper()
	baseURL := os.Getenv("DATABASE_URL")
	if baseURL == "" {
		t.Skip("DATABASE_URL is not set; run tests through `mise run check`")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	adminURL := replaceDatabaseName(baseURL, "postgres")
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect to postgres: %v", err)
	}
	if _, err := admin.Exec(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", testDBName)); err != nil {
		_ = admin.Close(ctx)
		t.Fatalf("drop test database: %v", err)
	}
	if _, err := admin.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s", testDBName)); err != nil {
		_ = admin.Close(ctx)
		t.Fatalf("create test database: %v", err)
	}
	if err := admin.Close(ctx); err != nil {
		t.Fatalf("close admin connection: %v", err)
	}

	t.Cleanup(func() { dropTestDB(t, adminURL) })

	testURL := replaceDatabaseName(baseURL, testDBName)
	if err := db.Migrate(ctx, testURL); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	pool, err := pgxpool.New(ctx, testURL)
	if err != nil {
		t.Fatalf("create test pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool, testURL
}

func newTestHTTP(t *testing.T, pool *pgxpool.Pool) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(server.NewAPIHandler(server.New(pool)))
	t.Cleanup(ts.Close)
	return ts
}

type httpResult struct {
	Status int
	Header http.Header
	Body   []byte
}

func doJSON(t *testing.T, method, rawURL string, body any) httpResult {
	t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request: %v", err)
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, rawURL, reader)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	return httpResult{Status: resp.StatusCode, Header: resp.Header, Body: data}
}

func decodeJSON[T any](t *testing.T, result httpResult) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(result.Body, &value); err != nil {
		t.Fatalf("decode response %q: %v", string(result.Body), err)
	}
	return value
}

func assertProblem(t *testing.T, result httpResult, status int, code api.ErrorCode) api.ProblemDetails {
	t.Helper()
	if result.Status != status {
		t.Fatalf("status = %d, want %d; body = %s", result.Status, status, result.Body)
	}
	if ct := result.Header.Get("Content-Type"); !strings.HasPrefix(ct, problemMimeType) {
		t.Fatalf("Content-Type = %q, want %s", ct, problemMimeType)
	}
	problem := decodeJSON[api.ProblemDetails](t, result)
	if problem.Code != code {
		t.Fatalf("problem code = %q, want %q; body = %s", problem.Code, code, result.Body)
	}
	if int(problem.Status) != status {
		t.Fatalf("problem status field = %d, want %d", problem.Status, status)
	}
	if problem.Detail == "" || problem.Title == "" {
		t.Fatalf("problem detail/title should not be empty: %+v", problem)
	}
	return problem
}

func dayStartAt(t *testing.T, date, hourMinute string) time.Time {
	t.Helper()
	parsed, err := time.ParseInLocation("2006-01-02 15:04", date+" "+hourMinute, policy.Location)
	if err != nil {
		t.Fatalf("parse time: %v", err)
	}
	return parsed
}

func TestHealthChecksDatabase(t *testing.T) {
	pool, testURL := setupTestDB(t)
	ts := newTestHTTP(t, pool)

	result := doJSON(t, http.MethodGet, ts.URL+"/api/health", nil)
	if result.Status != http.StatusOK {
		t.Fatalf("health status = %d, body = %s", result.Status, result.Body)
	}
	health := decodeJSON[api.HealthResponse](t, result)
	if health.Status != "ok" {
		t.Fatalf("health status body = %q, want ok", health.Status)
	}

	ctx := context.Background()
	closedPool, err := pgxpool.New(ctx, testURL)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	closedPool.Close()
	badServer := httptest.NewServer(server.NewAPIHandler(server.New(closedPool)))
	defer badServer.Close()

	badResult := doJSON(t, http.MethodGet, badServer.URL+"/api/health", nil)
	assertProblem(t, badResult, http.StatusServiceUnavailable, api.InternalError)
}

func TestMigrationsAreIdempotentAndSeeded(t *testing.T) {
	pool, testURL := setupTestDB(t)
	ctx := context.Background()
	if err := db.Migrate(ctx, testURL); err != nil {
		t.Fatalf("second migration run: %v", err)
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM event_types").Scan(&count); err != nil {
		t.Fatalf("count event types: %v", err)
	}
	if count != 3 {
		t.Fatalf("seeded event types = %d, want 3", count)
	}

	ts := newTestHTTP(t, pool)
	eventTypes := decodeJSON[[]api.EventType](t, doJSON(t, http.MethodGet, ts.URL+"/api/event-types", nil))
	ids := map[string]int{}
	for _, et := range eventTypes {
		ids[et.Id] = int(et.DurationMinutes)
	}
	if ids[seedIntroID] != 30 || ids[seedConsultID] != 60 || ids[seedDeepTalkID] != 90 {
		t.Fatalf("unexpected seed event types: %+v", ids)
	}
}

func TestEventTypesCreateListAndValidation(t *testing.T) {
	pool, _ := setupTestDB(t)
	ts := newTestHTTP(t, pool)

	createdResult := doJSON(t, http.MethodPost, ts.URL+"/api/event-types", api.CreateEventTypeRequest{
		Id:              "  pair-session  ",
		Title:           "  Парная сессия  ",
		Description:     "  Разбор задач вдвоём  ",
		DurationMinutes: 45,
	})
	if createdResult.Status != http.StatusCreated {
		t.Fatalf("create event type status = %d, body = %s", createdResult.Status, createdResult.Body)
	}
	created := decodeJSON[api.EventType](t, createdResult)
	if created.Id != "pair-session" {
		t.Fatalf("created event type id = %q, want pair-session", created.Id)
	}
	if created.Title != "Парная сессия" || created.Description != "Разбор задач вдвоём" || created.DurationMinutes != 45 {
		t.Fatalf("unexpected created event type: %+v", created)
	}

	// Duplicate titles are allowed.
	duplicate := doJSON(t, http.MethodPost, ts.URL+"/api/event-types", api.CreateEventTypeRequest{
		Id:              "pair-session-2",
		Title:           "Парная сессия",
		Description:     "Ещё одно описание",
		DurationMinutes: 15,
	})
	if duplicate.Status != http.StatusCreated {
		t.Fatalf("duplicate title status = %d, body = %s", duplicate.Status, duplicate.Body)
	}

	list := decodeJSON[[]api.EventType](t, doJSON(t, http.MethodGet, ts.URL+"/api/event-types", nil))
	if len(list) != 5 {
		t.Fatalf("event types count = %d, want 5 (3 seed + 2 created)", len(list))
	}

	invalidRequests := []struct {
		name string
		body any
	}{
		{"missing id", map[string]any{"title": "Название", "description": "Описание", "durationMinutes": 30}},
		{"empty id", api.CreateEventTypeRequest{Id: "   ", Title: "Название", Description: "Описание", DurationMinutes: 30}},
		{"uppercase id", api.CreateEventTypeRequest{Id: "Intro", Title: "Название", Description: "Описание", DurationMinutes: 30}},
		{"space in id", api.CreateEventTypeRequest{Id: "my type", Title: "Название", Description: "Описание", DurationMinutes: 30}},
		{"underscore in id", api.CreateEventTypeRequest{Id: "my_type", Title: "Название", Description: "Описание", DurationMinutes: 30}},
		{"leading hyphen", api.CreateEventTypeRequest{Id: "-intro", Title: "Название", Description: "Описание", DurationMinutes: 30}},
		{"trailing hyphen", api.CreateEventTypeRequest{Id: "intro-", Title: "Название", Description: "Описание", DurationMinutes: 30}},
		{"double hyphen", api.CreateEventTypeRequest{Id: "deep--session", Title: "Название", Description: "Описание", DurationMinutes: 30}},
		{"id too long", api.CreateEventTypeRequest{Id: strings.Repeat("a", 65), Title: "Название", Description: "Описание", DurationMinutes: 30}},
		{"non-latin id", api.CreateEventTypeRequest{Id: "привет", Title: "Название", Description: "Описание", DurationMinutes: 30}},
		{"empty title", api.CreateEventTypeRequest{Id: "valid-id", Title: "   ", Description: "Описание", DurationMinutes: 30}},
		{"empty description", api.CreateEventTypeRequest{Id: "valid-id", Title: "Название", Description: "", DurationMinutes: 30}},
		{"duration below min", api.CreateEventTypeRequest{Id: "valid-id", Title: "Название", Description: "Описание", DurationMinutes: 10}},
		{"duration not multiple of 15", api.CreateEventTypeRequest{Id: "valid-id", Title: "Название", Description: "Описание", DurationMinutes: 20}},
		{"duration above max", api.CreateEventTypeRequest{Id: "valid-id", Title: "Название", Description: "Описание", DurationMinutes: 555}},
		{"title too long", api.CreateEventTypeRequest{Id: "valid-id", Title: strings.Repeat("а", 1001), Description: "Описание", DurationMinutes: 30}},
	}
	for _, tc := range invalidRequests {
		t.Run(tc.name, func(t *testing.T) {
			result := doJSON(t, http.MethodPost, ts.URL+"/api/event-types", tc.body)
			assertProblem(t, result, http.StatusBadRequest, api.ValidationError)
		})
	}

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/event-types", strings.NewReader("{broken json"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("malformed JSON request: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	assertProblem(t, httpResult{Status: resp.StatusCode, Header: resp.Header, Body: body}, http.StatusBadRequest, api.ValidationError)
}

func TestEventTypeIDBoundariesAndDuplicateConflict(t *testing.T) {
	pool, _ := setupTestDB(t)
	ts := newTestHTTP(t, pool)

	validIDs := []string{"a", strings.Repeat("b", 64), "deep-session-2"}
	for _, id := range validIDs {
		result := doJSON(t, http.MethodPost, ts.URL+"/api/event-types", api.CreateEventTypeRequest{
			Id:              id,
			Title:           "Тип " + id,
			Description:     "Описание",
			DurationMinutes: 30,
		})
		if result.Status != http.StatusCreated {
			t.Fatalf("create event type with id %q: status = %d, body = %s", id, result.Status, result.Body)
		}
		if created := decodeJSON[api.EventType](t, result); created.Id != id {
			t.Fatalf("created id = %q, want %q", created.Id, id)
		}
	}

	duplicateSeed := doJSON(t, http.MethodPost, ts.URL+"/api/event-types", api.CreateEventTypeRequest{
		Id:              seedIntroID,
		Title:           "Ещё одно знакомство",
		Description:     "Описание",
		DurationMinutes: 30,
	})
	problem := assertProblem(t, duplicateSeed, http.StatusConflict, api.EventTypeExists)
	if problem.Detail != "Тип встречи с таким ID уже существует." {
		t.Fatalf("duplicate detail = %q", problem.Detail)
	}

	duplicateCustom := doJSON(t, http.MethodPost, ts.URL+"/api/event-types", api.CreateEventTypeRequest{
		Id:              "  a  ",
		Title:           "Дубликат",
		Description:     "Описание",
		DurationMinutes: 30,
	})
	assertProblem(t, duplicateCustom, http.StatusConflict, api.EventTypeExists)

	var customCount int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM event_types WHERE id = $1", "a").Scan(&customCount); err != nil {
		t.Fatalf("count custom event types: %v", err)
	}
	if customCount != 1 {
		t.Fatalf("event types with id a = %d, want 1", customCount)
	}

	const concurrentID = "race-slug"
	const attempts = 8
	var wg sync.WaitGroup
	results := make(chan httpResult, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			payload, _ := json.Marshal(api.CreateEventTypeRequest{
				Id:              concurrentID,
				Title:           fmt.Sprintf("Гонка %d", i),
				Description:     "Описание",
				DurationMinutes: 30,
			})
			req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/event-types", bytes.NewReader(payload))
			if err != nil {
				results <- httpResult{Status: -1}
				return
			}
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				results <- httpResult{Status: -1}
				return
			}
			body, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			results <- httpResult{Status: resp.StatusCode, Header: resp.Header, Body: body}
		}(i)
	}
	wg.Wait()
	close(results)

	created := 0
	conflicts := 0
	for result := range results {
		switch result.Status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			conflicts++
			assertProblem(t, result, http.StatusConflict, api.EventTypeExists)
		default:
			t.Fatalf("unexpected concurrent create result: status=%d body=%s", result.Status, result.Body)
		}
	}
	if created != 1 || conflicts != attempts-1 {
		t.Fatalf("created = %d, conflicts = %d; want 1 and %d", created, conflicts, attempts-1)
	}

	var raceCount int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM event_types WHERE id = $1", concurrentID).Scan(&raceCount); err != nil {
		t.Fatalf("count concurrent event types: %v", err)
	}
	if raceCount != 1 {
		t.Fatalf("event types with id %s = %d, want 1", concurrentID, raceCount)
	}
}

func TestAvailabilityWindowSlotsAndNotFound(t *testing.T) {
	pool, _ := setupTestDB(t)
	ts := newTestHTTP(t, pool)

	// Use a 120-minute type to verify step and unused day tail.
	customResult := doJSON(t, http.MethodPost, ts.URL+"/api/event-types", api.CreateEventTypeRequest{
		Id:              "long-meeting",
		Title:           "Длинная встреча",
		Description:     "Проверка шага слотов",
		DurationMinutes: 120,
	})
	if customResult.Status != http.StatusCreated {
		t.Fatalf("create event type status = %d", customResult.Status)
	}
	custom := decodeJSON[api.EventType](t, customResult)

	now := time.Now()
	expected := policy.WindowFrom(now, 30)
	availResult := doJSON(t, http.MethodGet, ts.URL+"/api/event-types/"+seedIntroID+"/availability", nil)
	if availResult.Status != http.StatusOK {
		t.Fatalf("availability status = %d, body = %s", availResult.Status, availResult.Body)
	}
	availability := decodeJSON[api.Availability](t, availResult)

	if availability.TimeZone != policy.TimeZone {
		t.Fatalf("timeZone = %q, want %q", availability.TimeZone, policy.TimeZone)
	}
	if availability.WindowStart != expected.Start || availability.WindowEnd != expected.End {
		t.Fatalf("window = %s..%s, want %s..%s", availability.WindowStart, availability.WindowEnd, expected.Start, expected.End)
	}
	if availability.EventType.Id != seedIntroID {
		t.Fatalf("availability eventType id = %s", availability.EventType.Id)
	}
	if len(availability.Days) != 14 {
		t.Fatalf("days count = %d, want 14", len(availability.Days))
	}

	firstDay := availability.Days[0]
	if firstDay.Date != expected.Start {
		t.Fatalf("first day = %s, want %s", firstDay.Date, expected.Start)
	}
	if len(firstDay.Slots) != 18 {
		t.Fatalf("30-minute slots = %d, want 18", len(firstDay.Slots))
	}
	firstSlot := firstDay.Slots[0]
	if firstSlot.Start.Format("15:04") != "09:00" || firstSlot.End.Format("15:04") != "09:30" {
		t.Fatalf("first slot = %v-%v", firstSlot.Start, firstSlot.End)
	}
	lastSlot := firstDay.Slots[len(firstDay.Slots)-1]
	if lastSlot.Start.Format("15:04") != "17:30" || lastSlot.End.Format("15:04") != "18:00" {
		t.Fatalf("last slot = %v-%v", lastSlot.Start, lastSlot.End)
	}
	if _, offset := firstSlot.Start.Zone(); offset != 3*60*60 {
		t.Fatalf("slot offset = %d seconds, want Moscow +03:00", offset)
	}
	if !strings.Contains(string(availResult.Body), `+03:00`) {
		t.Fatalf("availability response should contain explicit +03:00 offset: %s", availResult.Body)
	}
	for _, slot := range firstDay.Slots {
		if !slot.Available {
			t.Fatal("all slots should be available on a fresh database")
		}
	}

	customAvail := decodeJSON[api.Availability](t, doJSON(t, http.MethodGet, ts.URL+"/api/event-types/"+custom.Id+"/availability", nil))
	if len(customAvail.Days[0].Slots) != 4 {
		t.Fatalf("120-minute slots = %d, want 4", len(customAvail.Days[0].Slots))
	}
	wantStarts := []string{"09:00", "11:00", "13:00", "15:00"}
	for i, slot := range customAvail.Days[0].Slots {
		if got := slot.Start.Format("15:04"); got != wantStarts[i] {
			t.Fatalf("slot %d starts %s, want %s", i, got, wantStarts[i])
		}
	}

	notFound := doJSON(t, http.MethodGet, ts.URL+"/api/event-types/"+unknownSlug+"/availability", nil)
	assertProblem(t, notFound, http.StatusNotFound, api.EventTypeNotFound)

	oldSeedPath := doJSON(t, http.MethodGet, ts.URL+"/api/event-types/"+oldSeedIntroUUID+"/availability", nil)
	assertProblem(t, oldSeedPath, http.StatusNotFound, api.EventTypeNotFound)
}

func TestBookingCreationOverlapRulesAndConflictRefresh(t *testing.T) {
	pool, _ := setupTestDB(t)
	ts := newTestHTTP(t, pool)

	now := time.Now()
	window := policy.WindowFrom(now, 30)
	date := window.Days[0].Date
	at := func(hhmm string) time.Time { return dayStartAt(t, date, hhmm) }

	book := func(eventTypeID, guestName, guestContact, hhmm string) httpResult {
		return doJSON(t, http.MethodPost, ts.URL+"/api/bookings", api.CreateBookingRequest{
			EventTypeId:  eventTypeID,
			Start:        at(hhmm),
			GuestName:    guestName,
			GuestContact: guestContact,
		})
	}

	first := book(seedIntroID, "  Анна  ", "  anna@example.com  ", "09:00")
	if first.Status != http.StatusCreated {
		t.Fatalf("first booking status = %d, body = %s", first.Status, first.Body)
	}
	firstBooking := decodeJSON[api.Booking](t, first)
	if firstBooking.GuestName != "Анна" || firstBooking.GuestContact != "anna@example.com" {
		t.Fatalf("guest data not normalized: %+v", firstBooking)
	}
	if !firstBooking.Start.Equal(at("09:00")) || !firstBooking.End.Equal(at("09:30")) {
		t.Fatalf("first booking interval = %v..%v", firstBooking.Start, firstBooking.End)
	}
	if firstBooking.Id == uuid.Nil || firstBooking.EventTypeId != seedIntroID {
		t.Fatalf("unexpected booking ids: %+v", firstBooking)
	}
	if !strings.Contains(string(first.Body), `"start":"`+date+`T09:00:00+03:00"`) {
		t.Fatalf("booking start should be RFC3339 with Moscow offset: %s", first.Body)
	}

	// Adjacent interval is allowed.
	adjacent := book(seedIntroID, "Борис", "+7 900 000-00-00", "09:30")
	if adjacent.Status != http.StatusCreated {
		t.Fatalf("adjacent booking status = %d, body = %s", adjacent.Status, adjacent.Body)
	}

	// Exact repeat conflicts.
	exactConflict := book(seedIntroID, "Вера", "vera@example.com", "09:30")
	assertProblem(t, exactConflict, http.StatusConflict, api.SlotConflict)

	// Different type (60 min) partially overlapping existing 30-min bookings.
	partialConflict := book(seedConsultID, "Глеб", "gleb@example.com", "09:00")
	assertProblem(t, partialConflict, http.StatusConflict, api.SlotConflict)

	// Availability endpoint must reflect the conflict for both types.
	introAvail := decodeJSON[api.Availability](t, doJSON(t, http.MethodGet, ts.URL+"/api/event-types/"+seedIntroID+"/availability", nil))
	consultAvail := decodeJSON[api.Availability](t, doJSON(t, http.MethodGet, ts.URL+"/api/event-types/"+seedConsultID+"/availability", nil))

	findSlot := func(a api.Availability, hhmm string) api.Slot {
		want := at(hhmm)
		for _, slot := range a.Days[0].Slots {
			if slot.Start.Equal(want) {
				return slot
			}
		}
		t.Fatalf("slot %s not found", hhmm)
		return api.Slot{}
	}
	if slot := findSlot(introAvail, "09:00"); slot.Available {
		t.Fatal("09:00-09:30 is booked and must be unavailable")
	}
	if slot := findSlot(introAvail, "09:30"); slot.Available {
		t.Fatal("09:30-10:00 is booked and must be unavailable")
	}
	if slot := findSlot(introAvail, "11:00"); !slot.Available {
		t.Fatal("11:00-11:30 is free and must be available")
	}
	if slot := findSlot(consultAvail, "09:00"); slot.Available {
		t.Fatal("09:00-10:00 overlaps existing 30-min bookings and must be unavailable")
	}
	if slot := findSlot(consultAvail, "11:00"); !slot.Available {
		t.Fatal("11:00-12:00 is free and must be available")
	}
}

func TestBookingConflictPartialOverlapDifferentDurations(t *testing.T) {
	cases := []struct {
		name        string
		firstTypeID string
		firstStart  string
		firstLength time.Duration
		nextTypeID  string
		nextStart   string
	}{
		{
			name:        "60 minutes at 10:00 then 30 minutes at 10:30",
			firstTypeID: seedConsultID,
			firstStart:  "10:00",
			firstLength: 60 * time.Minute,
			nextTypeID:  seedIntroID,
			nextStart:   "10:30",
		},
		{
			name:        "30 minutes at 10:30 then 60 minutes at 10:00",
			firstTypeID: seedIntroID,
			firstStart:  "10:30",
			firstLength: 30 * time.Minute,
			nextTypeID:  seedConsultID,
			nextStart:   "10:00",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pool, _ := setupTestDB(t)
			ts := newTestHTTP(t, pool)

			window := policy.WindowFrom(time.Now(), 30)
			date := window.Days[0].Date
			at := func(hhmm string) time.Time { return dayStartAt(t, date, hhmm) }
			book := func(eventTypeID, guestName, guestContact, hhmm string) httpResult {
				return doJSON(t, http.MethodPost, ts.URL+"/api/bookings", api.CreateBookingRequest{
					EventTypeId:  eventTypeID,
					Start:        at(hhmm),
					GuestName:    guestName,
					GuestContact: guestContact,
				})
			}

			first := book(tc.firstTypeID, "Первый гость", "first@example.com", tc.firstStart)
			if first.Status != http.StatusCreated {
				t.Fatalf("first booking status = %d, body = %s", first.Status, first.Body)
			}
			firstBooking := decodeJSON[api.Booking](t, first)
			if got := firstBooking.End.Sub(firstBooking.Start); got != tc.firstLength {
				t.Fatalf("first booking duration = %v, want %v", got, tc.firstLength)
			}

			conflict := book(tc.nextTypeID, "Второй гость", "second@example.com", tc.nextStart)
			assertProblem(t, conflict, http.StatusConflict, api.SlotConflict)
		})
	}
}

func TestBookingValidationAndSlotUnavailable(t *testing.T) {
	pool, _ := setupTestDB(t)
	ts := newTestHTTP(t, pool)

	window := policy.WindowFrom(time.Now(), 30)
	date := window.Days[0].Date
	validStart := dayStartAt(t, date, "09:00")

	validBody := func() api.CreateBookingRequest {
		return api.CreateBookingRequest{
			EventTypeId:  seedIntroID,
			Start:        validStart,
			GuestName:    "Гость",
			GuestContact: "guest@example.com",
		}
	}

	t.Run("empty guest name", func(t *testing.T) {
		body := validBody()
		body.GuestName = "   "
		assertProblem(t, doJSON(t, http.MethodPost, ts.URL+"/api/bookings", body), http.StatusBadRequest, api.ValidationError)
	})
	t.Run("empty guest contact", func(t *testing.T) {
		body := validBody()
		body.GuestContact = ""
		assertProblem(t, doJSON(t, http.MethodPost, ts.URL+"/api/bookings", body), http.StatusBadRequest, api.ValidationError)
	})
	t.Run("too long guest contact", func(t *testing.T) {
		body := validBody()
		body.GuestContact = strings.Repeat("x", 201)
		assertProblem(t, doJSON(t, http.MethodPost, ts.URL+"/api/bookings", body), http.StatusBadRequest, api.ValidationError)
	})
	t.Run("unknown event type", func(t *testing.T) {
		body := validBody()
		body.EventTypeId = unknownSlug
		assertProblem(t, doJSON(t, http.MethodPost, ts.URL+"/api/bookings", body), http.StatusNotFound, api.EventTypeNotFound)
	})
	t.Run("old seed uuid after migration", func(t *testing.T) {
		body := validBody()
		body.EventTypeId = oldSeedIntroUUID
		assertProblem(t, doJSON(t, http.MethodPost, ts.URL+"/api/bookings", body), http.StatusNotFound, api.EventTypeNotFound)
	})

	unavailableStarts := []struct {
		name  string
		start time.Time
	}{
		{"today is outside window", dayStartAt(t, time.Now().In(policy.Location).Format("2006-01-02"), "09:00")},
		{"off-grid start", dayStartAt(t, date, "09:05")},
		{"evening start", dayStartAt(t, date, "18:00")},
		{"day 15 is outside window", dayStartAt(t, window.Days[13].Date, "09:00").AddDate(0, 0, 1)},
	}
	for _, tc := range unavailableStarts {
		t.Run(tc.name, func(t *testing.T) {
			body := validBody()
			body.Start = tc.start
			assertProblem(t, doJSON(t, http.MethodPost, ts.URL+"/api/bookings", body), http.StatusUnprocessableEntity, api.SlotUnavailable)
		})
	}
}

func TestUpcomingBookingsFilterAndSort(t *testing.T) {
	pool, _ := setupTestDB(t)
	ts := newTestHTTP(t, pool)

	empty := doJSON(t, http.MethodGet, ts.URL+"/api/bookings", nil)
	if empty.Status != http.StatusOK {
		t.Fatalf("empty list status = %d, body = %s", empty.Status, empty.Body)
	}
	if strings.TrimSpace(string(empty.Body)) != "[]" {
		t.Fatalf("empty list body = %s, want []", empty.Body)
	}

	window := policy.WindowFrom(time.Now(), 30)
	date := window.Days[0].Date
	book := func(hhmm, name string) api.Booking {
		result := doJSON(t, http.MethodPost, ts.URL+"/api/bookings", api.CreateBookingRequest{
			EventTypeId:  seedIntroID,
			Start:        dayStartAt(t, date, hhmm),
			GuestName:    name,
			GuestContact: name + "@example.com",
		})
		if result.Status != http.StatusCreated {
			t.Fatalf("book %s: status = %d, body = %s", hhmm, result.Status, result.Body)
		}
		return decodeJSON[api.Booking](t, result)
	}

	later := book("11:00", "Поздний")
	earlier := book("09:00", "Ранний")

	// Insert a past booking directly; it must not appear in the owner's upcoming list.
	pastStart := time.Now().Add(-48 * time.Hour)
	_, err := pool.Exec(context.Background(), `
		INSERT INTO bookings (id, event_type_id, start_at, end_at, guest_name, guest_contact)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		uuid.New(), seedIntroID, pastStart, pastStart.Add(30*time.Minute), "Прошлый", "past@example.com")
	if err != nil {
		t.Fatalf("insert past booking: %v", err)
	}

	result := doJSON(t, http.MethodGet, ts.URL+"/api/bookings", nil)
	if result.Status != http.StatusOK {
		t.Fatalf("upcoming list status = %d, body = %s", result.Status, result.Body)
	}
	var bookings []api.UpcomingBooking
	if err := json.Unmarshal(result.Body, &bookings); err != nil {
		t.Fatalf("decode upcoming bookings: %v", err)
	}
	if len(bookings) != 2 {
		t.Fatalf("upcoming count = %d, want 2; body = %s", len(bookings), result.Body)
	}
	if bookings[0].Id != earlier.Id || bookings[1].Id != later.Id {
		t.Fatalf("bookings not sorted ascending: %s, %s", bookings[0].Start, bookings[1].Start)
	}
	if bookings[0].GuestName != "Ранний" || bookings[0].EventType.Title != "Знакомство" || bookings[0].EventType.DurationMinutes != 30 {
		t.Fatalf("unexpected upcoming booking payload: %+v", bookings[0])
	}
	if bookings[0].GuestContact != "Ранний@example.com" {
		t.Fatalf("guest contact = %q", bookings[0].GuestContact)
	}
	if bookings[0].CreatedAt.IsZero() {
		t.Fatal("createdAt must be set")
	}
}

func TestConcurrentBookingsOnlyOneSucceeds(t *testing.T) {
	pool, _ := setupTestDB(t)
	ts := newTestHTTP(t, pool)

	window := policy.WindowFrom(time.Now(), 30)
	start := dayStartAt(t, window.Days[0].Date, "12:00")
	const attempts = 8

	var wg sync.WaitGroup
	results := make(chan httpResult, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			payload, _ := json.Marshal(api.CreateBookingRequest{
				EventTypeId:  seedIntroID,
				Start:        start,
				GuestName:    fmt.Sprintf("Гость %d", i),
				GuestContact: fmt.Sprintf("guest%d@example.com", i),
			})
			req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/bookings", bytes.NewReader(payload))
			if err != nil {
				results <- httpResult{Status: -1}
				return
			}
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				results <- httpResult{Status: -1}
				return
			}
			body, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			results <- httpResult{Status: resp.StatusCode, Header: resp.Header, Body: body}
		}(i)
	}
	wg.Wait()
	close(results)

	created := 0
	conflicts := 0
	for result := range results {
		switch result.Status {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			conflicts++
			assertProblem(t, result, http.StatusConflict, api.SlotConflict)
		default:
			t.Fatalf("unexpected concurrent result: status=%d body=%s", result.Status, result.Body)
		}
	}
	if created != 1 || conflicts != attempts-1 {
		t.Fatalf("created = %d, conflicts = %d; want 1 and %d", created, conflicts, attempts-1)
	}

	var count int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM bookings WHERE start_at = $1", start).Scan(&count); err != nil {
		t.Fatalf("count bookings: %v", err)
	}
	if count != 1 {
		t.Fatalf("bookings persisted = %d, want 1", count)
	}
}
