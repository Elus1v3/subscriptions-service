package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"subscriptions_service/internal/service"
	"subscriptions_service/internal/sql"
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

func HandleCreateSubscription(ctx context.Context, svc *service.SubscriptionService) http.HandlerFunc {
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

		created, err := svc.Create(ctx, subscription)
		if err != nil {
			slog.Error("create subscription: db error", "error", err, "service_name", subscription.ServiceName)
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(created)
	}
}

func HandleGetSubscription(ctx context.Context, svc *service.SubscriptionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		idStr := mux.Vars(r)["id"]
		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			slog.Warn("get subscription: invalid id", "id", idStr)
			writeJSONError(w, http.StatusBadRequest, "id must be positive integer")
			return
		}

		subscription, err := svc.Get(ctx, id)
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

func HandleGetAllSubscriptions(ctx context.Context, svc *service.SubscriptionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		q := r.URL.Query()
		page := 1
		pageSize := 20

		if v := q.Get("page"); v != "" {
			if p, err := strconv.Atoi(v); err != nil || p <= 0 {
				writeJSONError(w, http.StatusBadRequest, "page must be positive integer")
				return
			} else {
				page = p
			}
		}
		if v := q.Get("pageSize"); v != "" {
			if ps, err := strconv.Atoi(v); err != nil || ps <= 0 {
				writeJSONError(w, http.StatusBadRequest, "pageSize must be positive integer")
				return
			} else if ps > 100 {
				writeJSONError(w, http.StatusBadRequest, "pageSize must be <= 100")
				return
			} else {
				pageSize = ps
			}
		}

		offset := (page - 1) * pageSize

		subscriptions, err := svc.List(ctx, pageSize, offset)
		if err != nil {
			slog.Error("get all subscriptions: db error", "error", err)
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(subscriptions)
	}
}

func HandleGetTotalSubscriptionsCost(ctx context.Context, svc *service.SubscriptionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		q := r.URL.Query()
		startDate := q.Get("startDate")
		endDate := q.Get("endDate")
		userId := q.Get("userId")
		serviceName := q.Get("serviceName")

		if startDate == "" || endDate == "" {
			slog.Warn("get total cost: missing dates", "required", "startDate, endDate")
			writeJSONError(w, http.StatusBadRequest, "parameters startDate and endDate are required")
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
		if userId != "" {
			if _, err := uuid.Parse(userId); err != nil {
				slog.Warn("get total cost: invalid userId", "userId", userId, "error", err)
				writeJSONError(w, http.StatusBadRequest, "userId must be valid UUID")
				return
			}
		}

		total, err := svc.TotalCost(ctx, startDate, endDate, userId, serviceName)
		if err != nil {
			slog.Error("get total cost: db error", "error", err, "user_id", userId, "service_name", serviceName)
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]int{"total_price": total})
	}
}

func HandleChangeStartDate(ctx context.Context, svc *service.SubscriptionService) http.HandlerFunc {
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
			ServiceName *string `json:"service_name"`
			Price       *int    `json:"price"`
			StartDate   *string `json:"start_date"`
			EndDate     *string `json:"end_date"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			slog.Warn("update subscription: invalid json", "error", err)
			writeJSONError(w, http.StatusBadRequest, "invalid JSON")
			return
		}

		if body.ServiceName == nil && body.Price == nil && body.StartDate == nil && body.EndDate == nil {
			writeJSONError(w, http.StatusBadRequest, "at least one field must be provided")
			return
		}

		if body.Price != nil && *body.Price <= 0 {
			writeJSONError(w, http.StatusBadRequest, "price must be greater than 0")
			return
		}
		if body.StartDate != nil {
			if _, err := time.Parse("01-2006", *body.StartDate); err != nil {
				slog.Warn("update subscription: invalid start_date", "start_date", *body.StartDate, "error", err)
				writeJSONError(w, http.StatusBadRequest, "start_date must be in format MM-YYYY")
				return
			}
		}
		if body.EndDate != nil && *body.EndDate != "" {
			if _, err := time.Parse("01-2006", *body.EndDate); err != nil {
				slog.Warn("update subscription: invalid end_date", "end_date", *body.EndDate, "error", err)
				writeJSONError(w, http.StatusBadRequest, "end_date must be in format MM-YYYY")
				return
			}
		}

		updated, rows, err := svc.Update(ctx, id, sql.UpdateSubscriptionInput{
			ServiceName: body.ServiceName,
			Price:       body.Price,
			StartDate:   body.StartDate,
			EndDate:     body.EndDate,
		})
		if err != nil {
			slog.Error("update subscription: db error", "error", err, "id", id)
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if rows == 0 {
			writeJSONError(w, http.StatusNotFound, "subscription not found")
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(updated)
	}
}

func HandleDeleteSubscription(ctx context.Context, svc *service.SubscriptionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		idStr := mux.Vars(r)["id"]
		id, err := strconv.Atoi(idStr)
		if err != nil || id <= 0 {
			slog.Warn("delete subscription: invalid id", "id", idStr)
			writeJSONError(w, http.StatusBadRequest, "id must be a positive integer")
			return
		}

		rowsAffected, err := svc.Delete(ctx, id)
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
