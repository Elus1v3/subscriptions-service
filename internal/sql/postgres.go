package sql

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

type Subscription struct {
	Id          int    `json:"id"`
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserId      string `json:"user_id"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date,omitempty"`
}

type UpdateSubscriptionInput struct {
	ServiceName *string
	Price       *int
	StartDate   *string
	EndDate     *string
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
		INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		VALUES ($1, $2, $3, to_date($4, 'MM-YYYY'), to_date($5, 'MM-YYYY'))
		RETURNING id;
	`

	var id int
	err := conn.QueryRow(ctx, sqlQuery,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserId,
		subscription.StartDate,
		nilIfEmpty(subscription.EndDate),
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
	SELECT
		id,
		service_name,
		price,
		user_id,
		to_char(start_date, 'MM-YYYY') AS start_date,
		COALESCE(to_char(end_date, 'MM-YYYY'), '') AS end_date
	FROM subscriptions
	WHERE id = $1;
	`

	var subscription Subscription
	err := conn.QueryRow(ctx, sqlQuery, Id).Scan(
		&subscription.Id,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserId,
		&subscription.StartDate,
		&subscription.EndDate,
	)
	if err != nil {
		slog.Debug("get subscription failed", "id", Id, "error", err)
		return Subscription{}, err
	}
	slog.Debug("subscription fetched", "id", Id)
	return subscription, nil
}

func GetAllSubscriptions(ctx context.Context, conn *pgx.Conn, limit, offset int) ([]Subscription, error) {
	sqlQuery := `
	SELECT
		id,
		service_name,
		price,
		user_id,
		to_char(start_date, 'MM-YYYY') AS start_date,
		COALESCE(to_char(end_date, 'MM-YYYY'), '') AS end_date
	FROM subscriptions
	ORDER BY id
	LIMIT $1 OFFSET $2;
	`

	rows, err := conn.Query(ctx, sqlQuery, limit, offset)
	if err != nil {
		slog.Error("get all subscriptions failed", "error", err)
		return []Subscription{}, err
	}
	defer rows.Close()

	var subscriptions []Subscription
	for rows.Next() {
		var subscription Subscription
		if err := rows.Scan(
			&subscription.Id,
			&subscription.ServiceName,
			&subscription.Price,
			&subscription.UserId,
			&subscription.StartDate,
			&subscription.EndDate,
		); err != nil {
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
	WITH normalized AS (
		SELECT
			price,
			start_date AS sub_start,
			COALESCE(end_date, to_date($2, 'MM-YYYY')) AS sub_end
		FROM subscriptions
		WHERE start_date <= to_date($2, 'MM-YYYY')
		  AND COALESCE(end_date, to_date($2, 'MM-YYYY')) >= to_date($1, 'MM-YYYY')
		  AND ($3 = '' OR user_id = $3)
		  AND ($4 = '' OR service_name = $4)
	),
	overlaps AS (
		SELECT
			price,
			GREATEST(sub_start, to_date($1, 'MM-YYYY')) AS overlap_start,
			LEAST(sub_end, to_date($2, 'MM-YYYY'))     AS overlap_end
		FROM normalized
	)
	SELECT COALESCE(SUM(
		price * (
			(EXTRACT(YEAR FROM overlap_end) - EXTRACT(YEAR FROM overlap_start)) * 12 +
			(EXTRACT(MONTH FROM overlap_end) - EXTRACT(MONTH FROM overlap_start)) + 1
		)
	), 0) AS total_price
	FROM overlaps
	WHERE overlap_start <= overlap_end;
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

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func UpdateSubscription(ctx context.Context, conn *pgx.Conn, id int, in UpdateSubscriptionInput) (int64, error) {
	setParts := make([]string, 0, 4)
	args := make([]any, 0, 5)
	argPos := 1

	if in.ServiceName != nil {
		setParts = append(setParts, fmt.Sprintf("service_name = $%d", argPos))
		args = append(args, *in.ServiceName)
		argPos++
	}
	if in.Price != nil {
		setParts = append(setParts, fmt.Sprintf("price = $%d", argPos))
		args = append(args, *in.Price)
		argPos++
	}
	if in.StartDate != nil {
		setParts = append(setParts, fmt.Sprintf("start_date = $%d", argPos))
		args = append(args, *in.StartDate)
		argPos++
	}
	if in.EndDate != nil {
		setParts = append(setParts, fmt.Sprintf("end_date = $%d", argPos))
		args = append(args, nilIfEmpty(*in.EndDate))
		argPos++
	}

	if len(setParts) == 0 {
		return 0, nil
	}

	args = append(args, id)
	sqlQuery := fmt.Sprintf(`
		UPDATE subscriptions
		SET %s
		WHERE id = $%d;
	`, strings.Join(setParts, ", "), argPos)

	result, err := conn.Exec(ctx, sqlQuery, args...)
	if err != nil {
		slog.Error("update subscription failed", "error", err, "id", id)
		return 0, err
	}

	n := result.RowsAffected()
	slog.Info("subscription updated", "id", id, "rows_affected", n)
	return n, nil
}
