package http

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"repo-stat/api/internal/domain"
	"repo-stat/api/internal/dto"
)

var errorStatuses = []struct {
	err    error
	status int
}{
	{domain.ErrInvalidSlug, http.StatusBadRequest},
	{domain.ErrRepositoryNotFound, http.StatusNotFound},
	{domain.ErrSubscriptionNotFound, http.StatusNotFound},
	{domain.ErrSubscriptionExists, http.StatusConflict},
	{domain.ErrUpstreamRateLimited, http.StatusServiceUnavailable},
	{domain.ErrServiceUnavailable, http.StatusServiceUnavailable},
	{domain.ErrUpstreamFailure, http.StatusBadGateway},
}

func writeJSON(w http.ResponseWriter, log *slog.Logger, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Debug("write response", "error", err)
	}
}

func writeError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, context.Canceled):
		log.Debug("request canceled by client", "path", r.URL.Path)
		return
	case errors.Is(err, context.DeadlineExceeded):
		log.Warn("upstream timeout", "path", r.URL.Path, "error", err)
		writeJSON(w, log, http.StatusGatewayTimeout, dto.ErrorResponse{Error: "upstream timeout"})
		return
	}
	for _, mapping := range errorStatuses {
		if errors.Is(err, mapping.err) {
			log.Debug("request failed", "path", r.URL.Path, "status", mapping.status, "error", err)
			writeJSON(w, log, mapping.status, dto.ErrorResponse{Error: mapping.err.Error()})
			return
		}
	}
	log.Error("request failed", "path", r.URL.Path, "error", err)
	writeJSON(w, log, http.StatusInternalServerError, dto.ErrorResponse{Error: "internal server error"})
}
