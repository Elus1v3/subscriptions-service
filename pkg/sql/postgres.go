package sql

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

type Subscription struct {
	Id          int    `json:"id"`
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserId      string `json:"user_id"`
	StartDate   string `json:"start_date"`
}

func CreateConnection(ctx context.Context) (*pgx.Conn, error) {
	slog.Debug("loading .env")
	if err := godotenv.Load(); err != nil {
		slog.Warn("failed to load .env, using environment", "error", err)
	} else {
		slog.Debug("loaded .env")
	}
	slog.Info("connecting to postgres")
	conn, err := pgx.Connect(ctx, os.Getenv("POSTGRES_URL"))
	if err != nil {
		slog.Error("postgres connect failed", "error", err)
		return nil, err
	}
	return conn, nil
}

func CreateSubscription(ctx context.Context, conn *pgx.Conn, subscription Subscription) (int, error) {
	sqlQuery := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date)
		VALUES ($1, $2, $3, $4)
		RETURNING id;
	`

	var id int
	err := conn.QueryRow(ctx, sqlQuery,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserId,
		subscription.StartDate,
	).Scan(&id)

	if err != nil {
		slog.Error("create subscription failed", "error", err, "service_name", subscription.ServiceName, "user_id", subscription.UserId)
		return 0, err
	}
	slog.Info("subscription created", "id", id, "service_name", subscription.ServiceName, "user_id", subscription.UserId)
	return id, nil
}

func GetSubscription(ctx context.Context, conn *pgx.Conn, Id int) (Subscription, error) {
	sqlQuery := `
	SELECT * FROM subscriptions WHERE id = $1;
	`

	var subscription Subscription
	err := conn.QueryRow(ctx, sqlQuery, Id).Scan(&subscription.Id, &subscription.ServiceName, &subscription.Price, &subscription.UserId, &subscription.StartDate)
	if err != nil {
		slog.Debug("get subscription failed", "id", Id, "error", err)
		return Subscription{}, err
	}
	slog.Debug("subscription fetched", "id", Id)
	return subscription, nil
}

func GetAllSubscriptions(ctx context.Context, conn *pgx.Conn) ([]Subscription, error) {
	sqlQuery := `
	SELECT * FROM subscriptions;
	`

	rows, err := conn.Query(ctx, sqlQuery)
	if err != nil {
		slog.Error("get all subscriptions failed", "error", err)
		return []Subscription{}, err
	}
	defer rows.Close()

	var subscriptions []Subscription
	for rows.Next() {
		var subscription Subscription
		if err := rows.Scan(&subscription.Id, &subscription.ServiceName, &subscription.Price, &subscription.UserId, &subscription.StartDate); err != nil {
			slog.Error("scan subscription row failed", "error", err)
			return []Subscription{}, err
		}
		subscriptions = append(subscriptions, subscription)
	}
	slog.Info("fetched all subscriptions", "count", len(subscriptions))
	return subscriptions, nil
}

func GetTotalSubscriptionsCost(ctx context.Context, conn *pgx.Conn, startDate string, endDate string, userId string, serviceName string) (int, error) {
	sqlQuery := `
	SELECT COALESCE(SUM(price), 0) AS total_price
		FROM subscriptions
		WHERE to_date(start_date, 'MM-YYYY') >= to_date($1, 'MM-YYYY')
  		AND to_date(start_date, 'MM-YYYY') <= to_date($2, 'MM-YYYY')
  		AND user_id = $3
  		AND service_name = $4;
	`

	var total int
	err := conn.QueryRow(ctx, sqlQuery, startDate, endDate, userId, serviceName).Scan(&total)
	if err != nil {
		slog.Error("get total subscriptions cost failed", "error", err, "start_date", startDate, "end_date", endDate, "user_id", userId, "service_name", serviceName)
		return 0, err
	}
	slog.Info("total cost computed", "total", total, "user_id", userId, "service_name", serviceName, "start_date", startDate, "end_date", endDate)
	return total, nil
}

func ChangeStartDate(ctx context.Context, conn *pgx.Conn, Id int, newStartDate string) error {
	sqlQuery := `
	UPDATE subscriptions
	SET start_date = $1
	WHERE id = $2;
	`

	_, err := conn.Exec(ctx, sqlQuery, newStartDate, Id)
	if err != nil {
		slog.Error("change start date failed", "error", err, "id", Id, "new_start_date", newStartDate)
		return err
	}
	slog.Info("start date changed", "id", Id, "new_start_date", newStartDate)
	return nil
}

func DeleteSubscription(ctx context.Context, conn *pgx.Conn, Id int) (int64, error) {
	sqlQuery := `
		DELETE FROM subscriptions
		WHERE id = $1;
	`

	result, err := conn.Exec(ctx, sqlQuery, Id)
	if err != nil {
		slog.Error("delete subscription failed", "error", err, "id", Id)
		return 0, err
	}
	n := result.RowsAffected()
	slog.Info("subscription deleted", "id", Id, "rows_affected", n)
	return n, nil
}
