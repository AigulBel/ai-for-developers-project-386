package server

import (
	"context"

	"my-cal-app/backend/internal/api"
)

// Server implements the generated strict server interface.
// Handlers other than health are stubs until the corresponding backend tasks land.
type Server struct{}

func New() *Server {
	return &Server{}
}

func problem(code api.ErrorCode, detail string) api.ProblemDetails {
	return api.ProblemDetails{
		Type:   "about:blank",
		Title:  "Ошибка",
		Status: 500,
		Detail: detail,
		Code:   code,
	}
}

func (s *Server) HealthGetHealth(
	_ context.Context,
	_ api.HealthGetHealthRequestObject,
) (api.HealthGetHealthResponseObject, error) {
	return api.HealthGetHealth200JSONResponse{Status: "ok"}, nil
}

func (s *Server) EventTypesListEventTypes(
	_ context.Context,
	_ api.EventTypesListEventTypesRequestObject,
) (api.EventTypesListEventTypesResponseObject, error) {
	return api.EventTypesListEventTypes500ApplicationProblemPlusJSONResponse(
		problem(api.InternalError, "not implemented"),
	), nil
}

func (s *Server) EventTypesCreateEventType(
	_ context.Context,
	_ api.EventTypesCreateEventTypeRequestObject,
) (api.EventTypesCreateEventTypeResponseObject, error) {
	return api.EventTypesCreateEventType500ApplicationProblemPlusJSONResponse(
		problem(api.InternalError, "not implemented"),
	), nil
}

func (s *Server) EventTypesGetAvailability(
	_ context.Context,
	_ api.EventTypesGetAvailabilityRequestObject,
) (api.EventTypesGetAvailabilityResponseObject, error) {
	return api.EventTypesGetAvailability500ApplicationProblemPlusJSONResponse(
		problem(api.InternalError, "not implemented"),
	), nil
}

func (s *Server) BookingsListUpcomingBookings(
	_ context.Context,
	_ api.BookingsListUpcomingBookingsRequestObject,
) (api.BookingsListUpcomingBookingsResponseObject, error) {
	return api.BookingsListUpcomingBookings500ApplicationProblemPlusJSONResponse(
		problem(api.InternalError, "not implemented"),
	), nil
}

func (s *Server) BookingsCreateBooking(
	_ context.Context,
	_ api.BookingsCreateBookingRequestObject,
) (api.BookingsCreateBookingResponseObject, error) {
	return api.BookingsCreateBooking500ApplicationProblemPlusJSONResponse(
		problem(api.InternalError, "not implemented"),
	), nil
}
