package http

import (
	"log/slog"
	"net/http"

	"repo-stat/api/internal/domain"
	"repo-stat/api/internal/dto"
	"repo-stat/api/internal/usecase"
)

type Handlers struct {
	log           *slog.Logger
	health        *usecase.Health
	stats         *usecase.Stats
	subscriptions *usecase.Subscriptions
}

func NewHandlers(log *slog.Logger, health *usecase.Health, stats *usecase.Stats, subscriptions *usecase.Subscriptions) *Handlers {
	return &Handlers{log: log, health: health, stats: stats, subscriptions: subscriptions}
}

// Ping godoc
// @Summary     Health of the downstream services
// @Tags        health
// @Produce     json
// @Success     200 {object} dto.PingResponse
// @Router      /api/ping [get]
func (h *Handlers) Ping(w http.ResponseWriter, r *http.Request) {
	services := h.health.Check(r.Context())
	response := dto.PingResponse{Status: "ok", Services: make([]dto.ServiceStatus, 0, len(services))}
	for _, service := range services {
		if service.Status != domain.HealthUp {
			response.Status = "degraded"
		}
		response.Services = append(response.Services, dto.ServiceStatus{Name: service.Name, Status: string(service.Status)})
	}
	writeJSON(w, h.log, http.StatusOK, response)
}

// ListSubscriptions godoc
// @Summary     List subscriptions
// @Tags        subscriptions
// @Produce     json
// @Success     200 {object} dto.Slugs
// @Failure     429 {object} dto.ErrorResponse
// @Failure     502 {object} dto.ErrorResponse
// @Failure     503 {object} dto.ErrorResponse
// @Router      /subscriptions [get]
func (h *Handlers) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	slugs, err := h.subscriptions.List(r.Context())
	if err != nil {
		writeError(w, r, h.log, err)
		return
	}
	response := dto.Slugs{Slugs: make([]dto.Slug, 0, len(slugs))}
	for _, slug := range slugs {
		response.Slugs = append(response.Slugs, dto.Slug{Owner: slug.Owner, Repo: slug.Repo})
	}
	writeJSON(w, h.log, http.StatusOK, response)
}

// Subscribe godoc
// @Summary     Subscribe to a GitHub repository
// @Tags        subscriptions
// @Produce     json
// @Param       owner query string true "Repository owner"
// @Param       repo  query string true "Repository name"
// @Success     200 {object} dto.SubscribeResponse
// @Failure     400 {object} dto.ErrorResponse
// @Failure     404 {object} dto.ErrorResponse "repository not found on GitHub"
// @Failure     409 {object} dto.ErrorResponse
// @Failure     429 {object} dto.ErrorResponse
// @Failure     503 {object} dto.ErrorResponse
// @Router      /subscriptions [post]
func (h *Handlers) Subscribe(w http.ResponseWriter, r *http.Request) {
	slug := slugFromQuery(r)
	if err := h.subscriptions.Subscribe(r.Context(), slug); err != nil {
		writeError(w, r, h.log, err)
		return
	}
	writeJSON(w, h.log, http.StatusOK, dto.SubscribeResponse{Status: "subscribed", Owner: slug.Owner, Repo: slug.Repo})
}

// Unsubscribe godoc
// @Summary     Unsubscribe from a GitHub repository
// @Tags        subscriptions
// @Param       owner query string true "Repository owner"
// @Param       repo  query string true "Repository name"
// @Success     204
// @Failure     400 {object} dto.ErrorResponse
// @Failure     404 {object} dto.ErrorResponse "subscription not found"
// @Failure     429 {object} dto.ErrorResponse
// @Failure     503 {object} dto.ErrorResponse
// @Router      /subscriptions [delete]
func (h *Handlers) Unsubscribe(w http.ResponseWriter, r *http.Request) {
	if err := h.subscriptions.Unsubscribe(r.Context(), slugFromQuery(r)); err != nil {
		writeError(w, r, h.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// SubscriptionsInfo godoc
// @Summary     Statistics of subscribed repositories
// @Description Served from Redis when cached, otherwise from the processor service.
// @Tags        subscriptions
// @Produce     json
// @Success     200 {object} dto.Repos
// @Failure     429 {object} dto.ErrorResponse
// @Failure     502 {object} dto.ErrorResponse
// @Failure     503 {object} dto.ErrorResponse
// @Failure     504 {object} dto.ErrorResponse
// @Router      /subscriptions/info [get]
func (h *Handlers) SubscriptionsInfo(w http.ResponseWriter, r *http.Request) {
	repos, err := h.stats.GetSubInfo(r.Context())
	if err != nil {
		writeError(w, r, h.log, err)
		return
	}
	response := dto.Repos{Repos: make([]dto.Repo, 0, len(repos))}
	for _, repo := range repos {
		response.Repos = append(response.Repos, dto.Repo(repo))
	}
	writeJSON(w, h.log, http.StatusOK, response)
}

func slugFromQuery(r *http.Request) domain.Slug {
	query := r.URL.Query()
	return domain.Slug{Owner: query.Get("owner"), Repo: query.Get("repo")}
}
