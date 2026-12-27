// Package handlers
package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/cheezecakee/atlas/internal/core/application/mediator"
	"github.com/cheezecakee/atlas/internal/core/domain/exercise"
	"github.com/cheezecakee/atlas/internal/core/domain/muscle"
	"github.com/cheezecakee/atlas/internal/core/ports"
	"github.com/cheezecakee/atlas/pkg/web"
)

type Registry struct {
	bus mediator.Bus
}

func NewHandlerRegistry(bus mediator.Bus) *Registry {
	return &Registry{
		bus: bus,
	}
}

type Handler interface {
	Handle(ctx context.Context) (any, error)
}

func (h *Registry) ExecuteCommand(cmd mediator.Handler, hasBody bool, w http.ResponseWriter, r *http.Request) error {
	if hasBody {
		if err := json.NewDecoder(r.Body).Decode(cmd); err != nil {
			web.ClientError(w, http.StatusBadRequest)
			return err
		}
	}

	resp, err := h.bus.Send(r.Context(), cmd)
	if err != nil {
		respondError(w, err)
		return err
	}

	switch r.Method {
	case http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
	case http.MethodPut:
		web.Response(w, http.StatusOK, resp)
	default:
		web.Response(w, http.StatusCreated, resp)
	}

	return nil
}

func (h *Registry) ExecuteQuery(qry Handler, w http.ResponseWriter, r *http.Request) error {
	resp, err := h.bus.Send(r.Context(), qry)
	if err != nil {
		respondError(w, err)
		return err
	}

	web.Response(w, http.StatusOK, resp)
	return nil
}

func (h *Registry) DecodeCommand(w http.ResponseWriter, r *http.Request, req any) (any, error) {
	err := json.NewDecoder(r.Body).Decode(req)
	if err != nil {
		web.ClientError(w, http.StatusBadRequest)
		return nil, err
	}

	return req, nil
}

// first one is the command chain head

func (h *Registry) GetResp(w http.ResponseWriter, r *http.Request, cmd mediator.Handler) (any, error) {
	if err := json.NewDecoder(r.Body).Decode(cmd); err != nil {
		web.ClientError(w, http.StatusBadRequest)
		return nil, err
	}

	resp, err := h.bus.Send(r.Context(), cmd)
	if err != nil {
		respondError(w, err)
		return nil, err
	}

	return resp, nil
}

func respondError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ports.ErrExerciseNotFound),
		errors.Is(err, ports.ErrMuscleNotFound),
		errors.Is(err, ports.ErrExerciseAliasNotFound),
		errors.Is(err, ports.ErrExerciseMuscleNotFound):
		web.ErrorResponse(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ports.ErrDuplicateExercise),
		errors.Is(err, ports.ErrDuplicateExerciseAlias),
		errors.Is(err, ports.ErrDuplicateExerciseMuscle),
		errors.Is(err, ports.ErrMuscleInUse):
		web.ErrorResponse(w, http.StatusConflict, err.Error())
	case errors.Is(err, exercise.ErrEmptyName),
		errors.Is(err, exercise.ErrEmptyAliasName),
		errors.Is(err, exercise.ErrInvalidPosition),
		errors.Is(err, exercise.ErrInvalidActivationLevel),
		errors.Is(err, exercise.ErrInvalidLanguageCode),
		errors.Is(err, muscle.ErrEmptyMuscle),
		errors.Is(err, muscle.ErrInvalidMuscleGroup):
		web.ErrorResponse(w, http.StatusBadRequest, err.Error())
	default:
		web.ServerError(w, err)
	}
}
