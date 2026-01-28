package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"subscriptions_service/pkg/sql"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
)

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"error": msg,
	})
}

func HandleCreateSubscription(ctx context.Context, conn *pgx.Conn) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var subscription sql.Subscription
		if err := json.NewDecoder(r.Body).Decode(&subscription); err != nil {
			slog.Warn("create subscription: invalid json", "error", err)
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid json"})
			return
		}

		if subscription.ServiceName == "" {
			slog.Warn("create subscription: service_name required")
			writeJSONError(w, http.StatusBadRequest, "service_name is required")
			return
		}
		if subscription.Price <= 0 {
			slog.Warn("create subscription: invalid price", "price", subscription.Price)
			writeJSONError(w, http.StatusBadRequest, "price must be greater than 0")
			return
		}
		if _, err := uuid.Parse(subscription.UserId); err != nil {
			slog.Warn("create subscription: invalid user_id", "user_id", subscription.UserId, "error", err)
			writeJSONError(w, http.StatusBadRequest, "user_id must be valid UUID")
			return
		}
		if _, err := time.Parse("01-2006", subscription.StartDate); err != nil {
			slog.Warn("create subscription: invalid start_date", "start_date", subscription.StartDate, "error", err)
			writeJSONError(w, http.StatusBadRequest, "start_date must be in format MM-YYYY")
			return
		}

		id, err := sql.CreateSubscription(ctx, conn, subscription)
		if err != nil {
			slog.Error("create subscription: db error", "error", err, "service_name", subscription.ServiceName)
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		subscription.Id = id

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(subscription)
	}
}

func HandleGetSubscription(ctx context.Context, conn *pgx.Conn) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		idStr := mux.Vars(r)["id"]
		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			slog.Warn("get subscription: invalid id", "id", idStr)
			writeJSONError(w, http.StatusBadRequest, "id must be positive integer")
			return
		}

		subscription, err := sql.GetSubscription(ctx, conn, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				slog.Info("get subscription: not found", "id", id)
				writeJSONError(w, http.StatusNotFound, "subscription not found")
				return
			}
			slog.Error("get subscription: db error", "error", err, "id", id)
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(subscription)
	}
}

func HandleGetAllSubscriptions(ctx context.Context, conn *pgx.Conn) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		subscriptions, err := sql.GetAllSubscriptions(ctx, conn)
		if err != nil {
			slog.Error("get all subscriptions: db error", "error", err)
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(subscriptions)
	}
}

func HandleGetTotalSubscriptionsCost(ctx context.Context, conn *pgx.Conn) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		q := r.URL.Query()
		startDate := q.Get("startDate")
		endDate := q.Get("endDate")
		userId := q.Get("userId")
		serviceName := q.Get("serviceName")

		if startDate == "" || endDate == "" || userId == "" || serviceName == "" {
			slog.Warn("get total cost: missing params", "required", "startDate, endDate, userId, serviceName")
			writeJSONError(w, http.StatusBadRequest, "all parameters are required: startDate, endDate, userId, serviceName")
			return
		}
		if _, err := time.Parse("01-2006", startDate); err != nil {
			slog.Warn("get total cost: invalid startDate", "startDate", startDate, "error", err)
			writeJSONError(w, http.StatusBadRequest, "startDate must be in format MM-YYYY")
			return
		}
		if _, err := time.Parse("01-2006", endDate); err != nil {
			slog.Warn("get total cost: invalid endDate", "endDate", endDate, "error", err)
			writeJSONError(w, http.StatusBadRequest, "endDate must be in format MM-YYYY")
			return
		}
		if _, err := uuid.Parse(userId); err != nil {
			slog.Warn("get total cost: invalid userId", "userId", userId, "error", err)
			writeJSONError(w, http.StatusBadRequest, "userId must be valid UUID")
			return
		}

		total, err := sql.GetTotalSubscriptionsCost(ctx, conn, startDate, endDate, userId, serviceName)
		if err != nil {
			slog.Error("get total cost: db error", "error", err, "user_id", userId, "service_name", serviceName)
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]int{"total_price": total})
	}
}

func HandleChangeStartDate(ctx context.Context, conn *pgx.Conn) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		idStr := mux.Vars(r)["id"]
		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			slog.Warn("change start date: invalid id", "id", idStr)
			writeJSONError(w, http.StatusBadRequest, "id must be a positive integer")
			return
		}

		var body struct {
			NewStartDate string `json:"new_start_date"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			slog.Warn("change start date: invalid json", "error", err)
			writeJSONError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		if _, err := time.Parse("01-2006", body.NewStartDate); err != nil {
			slog.Warn("change start date: invalid new_start_date", "new_start_date", body.NewStartDate, "error", err)
			writeJSONError(w, http.StatusBadRequest, "new_start_date must be in format MM-YYYY")
			return
		}

		if err := sql.ChangeStartDate(ctx, conn, id, body.NewStartDate); err != nil {
			slog.Error("change start date: db error", "error", err, "id", id)
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		subscription, err := sql.GetSubscription(ctx, conn, id)
		if err != nil {
			slog.Error("change start date: get after update failed", "error", err, "id", id)
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(subscription)
	}
}

func HandleDeleteSubscription(ctx context.Context, conn *pgx.Conn) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		idStr := mux.Vars(r)["id"]
		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			slog.Warn("delete subscription: invalid id", "id", idStr)
			writeJSONError(w, http.StatusBadRequest, "id must be a positive integer")
			return
		}

		rowsAffected, err := sql.DeleteSubscription(ctx, conn, id)
		if err != nil {
			slog.Error("delete subscription: db error", "error", err, "id", id)
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if rowsAffected == 0 {
			slog.Info("delete subscription: not found", "id", id)
			writeJSONError(w, http.StatusNotFound, "subscription not found")
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "subscription deleted successfully"})
	}
}
