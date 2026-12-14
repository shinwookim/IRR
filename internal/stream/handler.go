package stream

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
type CreateInput struct {
	Body StreamInputParams
}
type UpdateInput struct {
	ID   int64 `path:"id" minimum:"1"`
	Body UpdateStreamInputParams
}
type StreamResponse struct {
	Body struct {
		Stream Stream `json:"stream"`
	}
}
type ListResponse struct {
	Body struct {
		Streams []Stream `json:"streams"`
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
		OperationID: "listStreams",
		Method:      http.MethodGet,
		Path:        "/streams",
		Summary:     "List available streams",
		Tags:        []string{"Streams"},
	}, h.list)
	huma.Register(api, huma.Operation{
		OperationID: "get-stream",
		Method:      http.MethodGet,
		Path:        "/streams/{id}",
		Summary:     "Get a stream",
		Tags:        []string{"Streams"},
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID:   "create-stream",
		Method:        http.MethodPost,
		Path:          "/streams",
		Summary:       "Create a stream",
		Tags:          []string{"Streams"},
		DefaultStatus: http.StatusCreated,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "update-stream",
		Method:      http.MethodPatch,
		Path:        "/streams/{id}",
		Summary:     "Update a stream",
		Tags:        []string{"Streams"},
	}, h.update)

	huma.Register(api, huma.Operation{
		OperationID: "delete-stream",
		Method:      http.MethodDelete,
		Path:        "/streams/{id}",
		Summary:     "Delete a stream",
		Tags:        []string{"Streams"},
	}, h.delete)
}

func (h *Handler) list(ctx context.Context, input *struct{}) (*ListResponse, error) {
	items, err := h.service.list(ctx)
	if err != nil {
		return nil, h.serviceError(err)
	}
	resp := &ListResponse{}
	resp.Body.Streams = items
	return resp, nil
}
func (h *Handler) get(ctx context.Context, input *IDInput) (*StreamResponse, error) {
	item, err := h.service.get(ctx, input.ID)
	if err != nil {
		return nil, h.serviceError(err)
	}
	resp := &StreamResponse{}
	resp.Body.Stream = item
	return resp, nil
}
func (h *Handler) create(ctx context.Context, input *CreateInput) (*StreamResponse, error) {
	item, err := h.service.create(ctx, input.Body)
	if err != nil {
		return nil, h.serviceError(err)
	}
	resp := &StreamResponse{}
	resp.Body.Stream = item
	return resp, nil
}
func (h *Handler) update(ctx context.Context, input *UpdateInput) (*StreamResponse, error) {

	item, err := h.service.update(ctx, input.ID, input.Body)
	if err != nil {
		return nil, h.serviceError(err)
	}
	resp := &StreamResponse{}
	resp.Body.Stream = item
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
		return huma.Error404NotFound("stream not found")
	case errors.Is(err, ErrInvalidInput):
		return huma.Error400BadRequest("invalid input")
	default:
		return huma.Error500InternalServerError("internal server error")
	}
}
