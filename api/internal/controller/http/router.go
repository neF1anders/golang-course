package http

import (
	"log/slog"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"

	_ "repo-stat/api/docs"
)

func NewRouter(handlers *Handlers, limiter RateLimiter, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ping", handlers.Ping)
	mux.HandleFunc("GET /subscriptions", handlers.ListSubscriptions)
	mux.HandleFunc("POST /subscriptions", handlers.Subscribe)
	mux.HandleFunc("DELETE /subscriptions", handlers.Unsubscribe)
	mux.HandleFunc("GET /subscriptions/info", handlers.SubscriptionsInfo)
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
	return RateLimit(limiter, log)(mux)
}
