package server

import (
	"context"
	"encoding/json"
	"errors"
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
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "invalid json",
			})
			return
		}

		if subscription.ServiceName == "" {
			writeJSONError(w, http.StatusBadRequest, "service_name is required")
			return
		}

		if subscription.Price <= 0 {
			writeJSONError(w, http.StatusBadRequest, "price must be greater than 0")
			return
		}

		if _, err := uuid.Parse(subscription.UserId); err != nil {
			writeJSONError(w, http.StatusBadRequest, "user_id must be valid UUID")
			return
		}

		if _, err := time.Parse("01-2006", subscription.StartDate); err != nil {
			writeJSONError(w, http.StatusBadRequest, "start_date must be in format MM-YYYY")
			return
		}

		id, err := sql.CreateSubscription(ctx, conn, subscription)
		if err != nil {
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
			writeJSONError(w, http.StatusBadRequest, "id must be positive integer")
			return
		}

		subscription, err := sql.GetSubscription(ctx, conn, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "subscription not found")
				return
			}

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
			writeJSONError(w, http.StatusBadRequest, "all parameters are required: startDate, endDate, userId, serviceName")
			return
		}

		if _, err := time.Parse("01-2006", startDate); err != nil {
			writeJSONError(w, http.StatusBadRequest, "startDate must be in format MM-YYYY")
			return
		}
		if _, err := time.Parse("01-2006", endDate); err != nil {
			writeJSONError(w, http.StatusBadRequest, "endDate must be in format MM-YYYY")
			return
		}

		if _, err := uuid.Parse(userId); err != nil {
			writeJSONError(w, http.StatusBadRequest, "userId must be valid UUID")
			return
		}

		total, err := sql.GetTotalSubscriptionsCost(ctx, conn, startDate, endDate, userId, serviceName)
		if err != nil {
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
			writeJSONError(w, http.StatusBadRequest, "id must be a positive integer")
			return
		}

		var body struct {
			NewStartDate string `json:"new_start_date"`
		}

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON")
			return
		}

		if _, err := time.Parse("01-2006", body.NewStartDate); err != nil {
			writeJSONError(w, http.StatusBadRequest, "new_start_date must be in format MM-YYYY")
			return
		}

		if err := sql.ChangeStartDate(ctx, conn, id, body.NewStartDate); err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}

		subscription, err := sql.GetSubscription(ctx, conn, id)
		if err != nil {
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
			writeJSONError(w, http.StatusBadRequest, "id must be a positive integer")
			return
		}

		rowsAffected, err := sql.DeleteSubscription(ctx, conn, id)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if rowsAffected == 0 {
			writeJSONError(w, http.StatusNotFound, "subscription not found")
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "subscription deleted successfully",
		})
	}
}
