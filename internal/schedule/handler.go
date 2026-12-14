package schedule

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type Handler struct {
	service *Service
}

type ListStreamsInput struct {
	Enabled bool `query:"filter_enabled" required:"false"`
}

type IDInput struct {
	ID int64 `path:"id" minimum:"1"`
}
type CreateInput struct {
	Body ScheduleInputParams
}
type UpdateInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body UpdateScheduleInputParams
}
type ScheduleResponse struct {
	Body struct {
		Schedule Schedule `json:"schedule"`
	}
}
type ListResponse struct {
	Body struct {
		Schedules []Schedule `json:"schedules"`
	}
}
type DeleteStatus struct {
	Status int
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "listSchedules",
		Method:      http.MethodGet,
		Path:        "/schedules",
		Summary:     "List available schedules",
		Tags:        []string{"Schedules"},
	}, h.list)
	huma.Register(api, huma.Operation{
		OperationID: "getSchedule",
		Method:      http.MethodGet,
		Path:        "/schedules/{id}",
		Summary:     "Get a schedule",
		Tags:        []string{"Schedules"},
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID:   "createSchedule",
		Method:        http.MethodPost,
		Path:          "/schedules",
		Summary:       "Create a schedule",
		Tags:          []string{"Schedules"},
		DefaultStatus: http.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "updateSchedule",
		Method:      http.MethodPatch,
		Path:        "/schedules/{id}",
		Summary:     "Update a schedule",
		Tags:        []string{"Schedules"},
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID: "deleteSchedule",
		Method:      http.MethodDelete,
		Path:        "/schedules/{id}",
		Summary:     "Delete a schedule",
		Tags:        []string{"Schedules"},
	}, h.delete)
}

func (h *Handler) list(ctx context.Context, input *ListStreamsInput) (*ListResponse, error) {
	var items []Schedule
	var err error
	if input.Enabled {
		items, err = h.service.listEnabled(ctx)
	} else {
		items, err = h.service.list(ctx)
	}
	if err != nil {
		return nil, h.serviceError(err)
	}
	resp := &ListResponse{}
	resp.Body.Schedules = items
	return resp, nil
}

func (h *Handler) get(ctx context.Context, input *IDInput) (*ScheduleResponse, error) {
	item, err := h.service.get(ctx, input.ID)
	if err != nil {
		return nil, h.serviceError(err)
	}
	resp := &ScheduleResponse{}
	resp.Body.Schedule = item
	return resp, nil
}

func (h *Handler) create(ctx context.Context, input *CreateInput) (*ScheduleResponse, error) {
	item, err := h.service.create(ctx, input.Body)
	if err != nil {
		return nil, h.serviceError(err)
	}
	resp := &ScheduleResponse{}
	resp.Body.Schedule = item
	return resp, nil
}

func (h *Handler) update(ctx context.Context, input *UpdateInput) (*ScheduleResponse, error) {
	item, err := h.service.update(ctx, input.ID, input.Body)
	if err != nil {
		return nil, h.serviceError(err)
	}
	resp := &ScheduleResponse{}
	resp.Body.Schedule = item
	return resp, nil
}

func (h *Handler) delete(ctx context.Context, input *IDInput) (*DeleteStatus, error) {
	err := h.service.delete(ctx, input.ID)
	if err != nil {
		return nil, h.serviceError(err)
	}
	return &DeleteStatus{Status: http.StatusNoContent}, nil

}

func (h *Handler) serviceError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return huma.Error404NotFound("schedule not found")
	case errors.Is(err, ErrInvalidInput):
		return huma.Error400BadRequest("invalid input")
	default:
		return huma.Error500InternalServerError("internal server error")
	}
}
