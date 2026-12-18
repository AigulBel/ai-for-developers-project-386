package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"my-cal-app/backend/internal/api"
	"my-cal-app/backend/internal/policy"
)

const (
	maxTitleLength       = 1000
	maxDescriptionLength = 1000
	maxGuestNameLength   = 100
	maxGuestContactLen   = 200
)

// Server implements the generated strict server interface.
type Server struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func New(pool *pgxpool.Pool) *Server {
	return &Server{pool: pool, now: time.Now}
}

// NewAPIHandler mounts the generated API routes with RFC 9457 error handlers.
func NewAPIHandler(s *Server) http.Handler {
	mux := http.NewServeMux()
	strictHandler := api.NewStrictHandlerWithOptions(s, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			log.Printf("decode request: %v", err)
			writeProblem(w, http.StatusBadRequest, api.ValidationError, "Некорректный запрос", "Проверьте формат и состав полей запроса.")
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			log.Printf("write response: %v", err)
			writeProblem(w, http.StatusInternalServerError, api.InternalError, "Внутренняя ошибка", "Не удалось сформировать ответ сервера.")
		},
	})
	handler := api.HandlerWithOptions(strictHandler, api.StdHTTPServerOptions{
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			var invalid *api.InvalidParamFormatError
			if errors.As(err, &invalid) && invalid.ParamName == "eventTypeId" {
				writeEventTypeNotFound(w)
				return
			}
			writeProblem(w, http.StatusBadRequest, api.ValidationError, "Некорректный запрос", "Проверьте параметры запроса.")
		},
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/api/bookings" && hasInvalidEventTypeID(r) {
			writeEventTypeNotFound(w)
			return
		}
		handler.ServeHTTP(w, r)
	})
}

func writeEventTypeNotFound(w http.ResponseWriter) {
	writeProblem(w, http.StatusNotFound, api.EventTypeNotFound, "Тип встречи не найден", "Тип встречи с указанным идентификатором не найден.")
}

// hasInvalidEventTypeID detects a present eventTypeId that is not a UUID so the
// API can answer with event_type_not_found instead of a generic JSON decode error.
func hasInvalidEventTypeID(r *http.Request) bool {
	if r.Body == nil {
		return false
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return false
	}
	r.Body = io.NopCloser(bytes.NewReader(body))

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(body, &payload); err != nil {
		return false
	}
	raw, ok := payload["eventTypeId"]
	if !ok {
		return false
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return false
	}
	_, err = uuid.Parse(value)
	return err != nil
}

func problemDetails(status int, code api.ErrorCode, title, detail string) api.ProblemDetails {
	return api.ProblemDetails{
		Type:   "about:blank",
		Title:  title,
		Status: int32(status),
		Detail: detail,
		Code:   code,
	}
}

func writeProblem(w http.ResponseWriter, status int, code api.ErrorCode, title, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(problemDetails(status, code, title, detail))
}

func (s *Server) HealthGetHealth(
	ctx context.Context,
	_ api.HealthGetHealthRequestObject,
) (api.HealthGetHealthResponseObject, error) {
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(pingCtx); err != nil {
		return api.HealthGetHealth503ApplicationProblemPlusJSONResponse(
			problemDetails(http.StatusServiceUnavailable, api.InternalError, "Сервис недоступен", "База данных недоступна."),
		), nil
	}
	return api.HealthGetHealth200JSONResponse{Status: "ok"}, nil
}

func (s *Server) EventTypesListEventTypes(
	ctx context.Context,
	_ api.EventTypesListEventTypesRequestObject,
) (api.EventTypesListEventTypesResponseObject, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, title, description, duration_minutes
		FROM event_types
		ORDER BY created_at ASC, id ASC`)
	if err != nil {
		return api.EventTypesListEventTypes500ApplicationProblemPlusJSONResponse(
			internalProblem(),
		), nil
	}
	defer rows.Close()

	eventTypes := make([]api.EventType, 0)
	for rows.Next() {
		var et api.EventType
		if err := rows.Scan(&et.Id, &et.Title, &et.Description, &et.DurationMinutes); err != nil {
			return api.EventTypesListEventTypes500ApplicationProblemPlusJSONResponse(
				internalProblem(),
			), nil
		}
		eventTypes = append(eventTypes, et)
	}
	if err := rows.Err(); err != nil {
		return api.EventTypesListEventTypes500ApplicationProblemPlusJSONResponse(
			internalProblem(),
		), nil
	}
	return api.EventTypesListEventTypes200JSONResponse(eventTypes), nil
}

func (s *Server) EventTypesCreateEventType(
	ctx context.Context,
	request api.EventTypesCreateEventTypeRequestObject,
) (api.EventTypesCreateEventTypeResponseObject, error) {
	if request.Body == nil {
		return api.EventTypesCreateEventType400ApplicationProblemPlusJSONResponse(
			validationProblem("Заполните поля типа встречи."),
		), nil
	}

	body := request.Body
	title, okTitle := normalizeText(body.Title, 1, maxTitleLength)
	description, okDescription := normalizeText(body.Description, 1, maxDescriptionLength)
	if !okTitle || !okDescription {
		return api.EventTypesCreateEventType400ApplicationProblemPlusJSONResponse(
			validationProblem("Название и описание обязательны и не должны превышать допустимую длину."),
		), nil
	}
	if !policy.ValidDuration(int(body.DurationMinutes)) {
		return api.EventTypesCreateEventType400ApplicationProblemPlusJSONResponse(
			validationProblem("Длительность должна быть от 15 до 540 минут и кратна 15."),
		), nil
	}

	var et api.EventType
	err := s.pool.QueryRow(ctx, `
		INSERT INTO event_types (id, title, description, duration_minutes)
		VALUES ($1, $2, $3, $4)
		RETURNING id, title, description, duration_minutes`,
		uuid.New(), title, description, body.DurationMinutes,
	).Scan(&et.Id, &et.Title, &et.Description, &et.DurationMinutes)
	if err != nil {
		log.Printf("create event type: %v", err)
		return api.EventTypesCreateEventType500ApplicationProblemPlusJSONResponse(
			internalProblem(),
		), nil
	}
	return api.EventTypesCreateEventType201JSONResponse(et), nil
}

func (s *Server) EventTypesGetAvailability(
	ctx context.Context,
	request api.EventTypesGetAvailabilityRequestObject,
) (api.EventTypesGetAvailabilityResponseObject, error) {
	eventType, err := s.getEventType(ctx, request.EventTypeId)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.EventTypesGetAvailability404ApplicationProblemPlusJSONResponse(
			notFoundProblem(),
		), nil
	}
	if err != nil {
		log.Printf("get event type: %v", err)
		return api.EventTypesGetAvailability500ApplicationProblemPlusJSONResponse(
			internalProblem(),
		), nil
	}

	window := policy.WindowFrom(s.now(), int(eventType.DurationMinutes))
	rangeStart, err := time.ParseInLocation("2006-01-02", window.Start, policy.Location)
	if err != nil {
		return api.EventTypesGetAvailability500ApplicationProblemPlusJSONResponse(internalProblem()), nil
	}
	rangeEnd, err := time.ParseInLocation("2006-01-02", window.End, policy.Location)
	if err != nil {
		return api.EventTypesGetAvailability500ApplicationProblemPlusJSONResponse(internalProblem()), nil
	}
	rangeEnd = rangeEnd.AddDate(0, 0, 1)

	booked, err := s.bookedIntervals(ctx, rangeStart, rangeEnd)
	if err != nil {
		log.Printf("list booked intervals: %v", err)
		return api.EventTypesGetAvailability500ApplicationProblemPlusJSONResponse(
			internalProblem(),
		), nil
	}

	days := make([]api.AvailabilityDay, 0, len(window.Days))
	for _, day := range window.Days {
		slots := make([]api.Slot, 0, len(day.Slots))
		for _, candidate := range day.Slots {
			available := true
			for _, interval := range booked {
				if policy.Overlaps(candidate.Start, candidate.End, interval.Start, interval.End) {
					available = false
					break
				}
			}
			slots = append(slots, api.Slot{
				Start:     candidate.Start.In(policy.Location),
				End:       candidate.End.In(policy.Location),
				Available: available,
			})
		}
		days = append(days, api.AvailabilityDay{Date: day.Date, Slots: slots})
	}

	return api.EventTypesGetAvailability200JSONResponse(api.Availability{
		EventType:   eventType,
		TimeZone:    policy.TimeZone,
		WindowStart: window.Start,
		WindowEnd:   window.End,
		Days:        days,
	}), nil
}

func (s *Server) BookingsListUpcomingBookings(
	ctx context.Context,
	_ api.BookingsListUpcomingBookingsRequestObject,
) (api.BookingsListUpcomingBookingsResponseObject, error) {
	now := s.now()
	rows, err := s.pool.Query(ctx, `
		SELECT b.id, b.start_at, b.end_at, b.guest_name, b.guest_contact, b.created_at,
		       et.id, et.title, et.description, et.duration_minutes
		FROM bookings b
		JOIN event_types et ON et.id = b.event_type_id
		WHERE b.start_at >= $1
		ORDER BY b.start_at ASC, b.id ASC`, now)
	if err != nil {
		log.Printf("list upcoming bookings: %v", err)
		return api.BookingsListUpcomingBookings500ApplicationProblemPlusJSONResponse(
			internalProblem(),
		), nil
	}
	defer rows.Close()

	bookings := make([]api.UpcomingBooking, 0)
	for rows.Next() {
		var booking api.UpcomingBooking
		if err := rows.Scan(
			&booking.Id,
			&booking.Start,
			&booking.End,
			&booking.GuestName,
			&booking.GuestContact,
			&booking.CreatedAt,
			&booking.EventType.Id,
			&booking.EventType.Title,
			&booking.EventType.Description,
			&booking.EventType.DurationMinutes,
		); err != nil {
			log.Printf("scan upcoming booking: %v", err)
			return api.BookingsListUpcomingBookings500ApplicationProblemPlusJSONResponse(
				internalProblem(),
			), nil
		}
		booking.Start = booking.Start.In(policy.Location)
		booking.End = booking.End.In(policy.Location)
		booking.CreatedAt = booking.CreatedAt.In(policy.Location)
		bookings = append(bookings, booking)
	}
	if err := rows.Err(); err != nil {
		log.Printf("iterate upcoming bookings: %v", err)
		return api.BookingsListUpcomingBookings500ApplicationProblemPlusJSONResponse(
			internalProblem(),
		), nil
	}
	return api.BookingsListUpcomingBookings200JSONResponse(bookings), nil
}

func (s *Server) BookingsCreateBooking(
	ctx context.Context,
	request api.BookingsCreateBookingRequestObject,
) (api.BookingsCreateBookingResponseObject, error) {
	if request.Body == nil {
		return api.BookingsCreateBooking400ApplicationProblemPlusJSONResponse(
			validationProblem("Заполните поля бронирования."),
		), nil
	}

	body := request.Body
	guestName, okName := normalizeText(body.GuestName, 1, maxGuestNameLength)
	guestContact, okContact := normalizeText(body.GuestContact, 1, maxGuestContactLen)
	if !okName || !okContact {
		return api.BookingsCreateBooking400ApplicationProblemPlusJSONResponse(
			validationProblem("Имя и контакт обязательны и не должны превышать допустимую длину."),
		), nil
	}
	if body.Start.IsZero() {
		return api.BookingsCreateBooking400ApplicationProblemPlusJSONResponse(
			validationProblem("Укажите время начала встречи."),
		), nil
	}

	eventType, err := s.getEventType(ctx, body.EventTypeId)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.BookingsCreateBooking404ApplicationProblemPlusJSONResponse(
			notFoundProblem(),
		), nil
	}
	if err != nil {
		log.Printf("get event type for booking: %v", err)
		return api.BookingsCreateBooking500ApplicationProblemPlusJSONResponse(
			internalProblem(),
		), nil
	}

	slot, ok := policy.CandidateSlot(s.now(), int(eventType.DurationMinutes), body.Start)
	if !ok {
		return api.BookingsCreateBooking422ApplicationProblemPlusJSONResponse(
			api.ProblemDetails{
				Type:   "about:blank",
				Title:  "Слот недоступен",
				Status: http.StatusUnprocessableEntity,
				Detail: "Выбранное время вне окна записи, рабочих часов или не совпадает с доступным стартом.",
				Code:   api.SlotUnavailable,
			},
		), nil
	}

	bookingID := uuid.New()
	var createdAt time.Time
	err = s.pool.QueryRow(ctx, `
		INSERT INTO bookings (id, event_type_id, start_at, end_at, guest_name, guest_contact)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING created_at`,
		bookingID, eventType.Id, slot.Start, slot.End, guestName, guestContact,
	).Scan(&createdAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23P01" {
			return api.BookingsCreateBooking409ApplicationProblemPlusJSONResponse(
				api.ProblemDetails{
					Type:   "about:blank",
					Title:  "Время уже занято",
					Status: http.StatusConflict,
					Detail: "Выбранное время пересекается с уже существующей записью. Выберите другой свободный слот.",
					Code:   api.SlotConflict,
				},
			), nil
		}
		log.Printf("create booking: %v", err)
		return api.BookingsCreateBooking500ApplicationProblemPlusJSONResponse(
			internalProblem(),
		), nil
	}

	return api.BookingsCreateBooking201JSONResponse(api.Booking{
		Id:           bookingID,
		EventTypeId:  eventType.Id,
		Start:        slot.Start.In(policy.Location),
		End:          slot.End.In(policy.Location),
		GuestName:    guestName,
		GuestContact: guestContact,
		CreatedAt:    createdAt.In(policy.Location),
	}), nil
}

type bookedInterval struct {
	Start time.Time
	End   time.Time
}

func (s *Server) getEventType(ctx context.Context, id uuid.UUID) (api.EventType, error) {
	var et api.EventType
	err := s.pool.QueryRow(ctx, `
		SELECT id, title, description, duration_minutes
		FROM event_types
		WHERE id = $1`, id,
	).Scan(&et.Id, &et.Title, &et.Description, &et.DurationMinutes)
	return et, err
}

func (s *Server) bookedIntervals(ctx context.Context, from, to time.Time) ([]bookedInterval, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT start_at, end_at
		FROM bookings
		WHERE start_at < $2 AND end_at > $1`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	intervals := make([]bookedInterval, 0)
	for rows.Next() {
		var interval bookedInterval
		if err := rows.Scan(&interval.Start, &interval.End); err != nil {
			return nil, err
		}
		intervals = append(intervals, interval)
	}
	return intervals, rows.Err()
}

func normalizeText(value string, minLen, maxLen int) (string, bool) {
	value = strings.TrimSpace(value)
	length := utf8.RuneCountInString(value)
	return value, length >= minLen && length <= maxLen
}

func validationProblem(detail string) api.ProblemDetails {
	return problemDetails(http.StatusBadRequest, api.ValidationError, "Некорректный запрос", detail)
}

func notFoundProblem() api.ProblemDetails {
	return problemDetails(http.StatusNotFound, api.EventTypeNotFound, "Тип встречи не найден", "Тип встречи с указанным идентификатором не найден.")
}

func internalProblem() api.ProblemDetails {
	return problemDetails(http.StatusInternalServerError, api.InternalError, "Внутренняя ошибка", "Внутренняя ошибка сервера. Попробуйте позже.")
}
