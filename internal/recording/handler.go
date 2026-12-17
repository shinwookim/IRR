package recording

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type Handler struct {
	service *Service
}

type IDInput struct {
	ID int64 `path:"id" minimum:"1"`
}
type ListRecordingsInput struct {
	Status RecordingState `query:"status" enum:"scheduled,starting,recording,completed,failed" required:"false"`
}
type RecordingResponse struct {
	Body struct {
		Recording Recording `json:"recording"`
	}
}
type ListResponse struct {
	Body struct {
		Recordings []Recording `json:"recordings"`
	}
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "listRecordings",
		Method:      http.MethodGet,
		Path:        "/recordings",
		Summary:     "List available recordings",
		Tags:        []string{"Recordings"},
	}, h.list)
	huma.Register(api, huma.Operation{
		OperationID: "getRecording",
		Method:      http.MethodGet,
		Path:        "/recordings/{id}",
		Summary:     "Get a recording",
		Tags:        []string{"Recordings"},
	}, h.get)
}

func (h *Handler) list(ctx context.Context, input *ListRecordingsInput) (*ListResponse, error) {
	var items []Recording
	var err error
	if input.Status != "" {
		items, err = h.service.listByStatus(ctx, input.Status)
	} else {
		items, err = h.service.list(ctx)
	}
	if err != nil {
		return nil, h.serviceError(err)
	}
	resp := &ListResponse{}
	resp.Body.Recordings = items
	return resp, nil
}

func (h *Handler) get(ctx context.Context, input *IDInput) (*RecordingResponse, error) {
	item, err := h.service.get(ctx, input.ID)
	if err != nil {
		return nil, h.serviceError(err)
	}
	resp := &RecordingResponse{}
	resp.Body.Recording = item
	return resp, nil
}

func (h *Handler) serviceError(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return huma.Error404NotFound("recording not found")
	case errors.Is(err, ErrInvalidInput):
		return huma.Error400BadRequest("invalid input")
	default:
		return huma.Error500InternalServerError("internal server error")
	}
}
