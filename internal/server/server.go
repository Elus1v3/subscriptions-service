package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"subscriptions_service/internal/service"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(wrapped, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr,
			"status", wrapped.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (w *responseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func NewRouter(ctx context.Context, conn *pgx.Conn) http.Handler {
	svc := service.NewSubscriptionService(conn)

	router := mux.NewRouter()
	router.Use(loggingMiddleware)

	router.Path("/subscriptions").Methods("POST").HandlerFunc(HandleCreateSubscription(ctx, svc))
	router.Path("/subscriptions/total").Methods("GET").HandlerFunc(HandleGetTotalSubscriptionsCost(ctx, svc))
	router.Path("/subscriptions/{id}").Methods("GET").HandlerFunc(HandleGetSubscription(ctx, svc))
	router.Path("/subscriptions").Methods("GET").HandlerFunc(HandleGetAllSubscriptions(ctx, svc))
	router.Path("/subscriptions/{id}").Methods("PATCH").HandlerFunc(HandleChangeStartDate(ctx, svc))
	router.Path("/subscriptions/{id}").Methods("DELETE").HandlerFunc(HandleDeleteSubscription(ctx, svc))

	return router
}
