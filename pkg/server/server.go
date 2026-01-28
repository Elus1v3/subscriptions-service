package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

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

func StartServer(ctx context.Context, conn *pgx.Conn) error {
	router := mux.NewRouter()
	router.Use(loggingMiddleware)

	router.Path("/subscriptions").Methods("POST").HandlerFunc(HandleCreateSubscription(ctx, conn))
	router.Path("/subscriptions/total").Methods("GET").HandlerFunc(HandleGetTotalSubscriptionsCost(ctx, conn))
	router.Path("/subscriptions/{id}").Methods("GET").HandlerFunc(HandleGetSubscription(ctx, conn))
	router.Path("/subscriptions").Methods("GET").HandlerFunc(HandleGetAllSubscriptions(ctx, conn))
	router.Path("/subscriptions/{id}").Methods("PATCH").HandlerFunc(HandleChangeStartDate(ctx, conn))
	router.Path("/subscriptions/{id}").Methods("DELETE").HandlerFunc(HandleDeleteSubscription(ctx, conn))

	slog.Info("server listening", "addr", ":8081")
	if err := http.ListenAndServe(":8081", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			slog.Info("server shut down")
			return nil
		}
		slog.Error("server listen error", "error", err)
		return err
	}
	return nil
}
