package sql

import (
	"context"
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
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}
	return pgx.Connect(ctx, os.Getenv("POSTGRES_URL"))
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
		return 0, err
	}

	return id, nil
}

func GetSubscription(ctx context.Context, conn *pgx.Conn, Id int) (Subscription, error) {
	sqlQuery := `
	SELECT * FROM subscriptions WHERE id = $1;
	`

	var subscription Subscription
	err := conn.QueryRow(ctx, sqlQuery, Id).Scan(&subscription.Id, &subscription.ServiceName, &subscription.Price, &subscription.UserId, &subscription.StartDate)
	if err != nil {
		return Subscription{}, err
	}

	return subscription, nil
}

func GetAllSubscriptions(ctx context.Context, conn *pgx.Conn) ([]Subscription, error) {
	sqlQuery := `
	SELECT * FROM subscriptions;
	`

	rows, err := conn.Query(ctx, sqlQuery)
	if err != nil {
		return []Subscription{}, err
	}
	defer rows.Close()

	var subscriptions []Subscription
	for rows.Next() {
		var subscription Subscription

		err := rows.Scan(&subscription.Id, &subscription.ServiceName, &subscription.Price, &subscription.UserId, &subscription.StartDate)
		if err != nil {
			return []Subscription{}, err
		}

		subscriptions = append(subscriptions, subscription)
	}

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
		return 0, nil
	}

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
		return err
	}

	return nil
}

func DeleteSubscription(ctx context.Context, conn *pgx.Conn, Id int) (int64, error) {
	sqlQuery := `
		DELETE FROM subscriptions
		WHERE id = $1;
	`

	result, err := conn.Exec(ctx, sqlQuery, Id)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}
