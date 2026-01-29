package service

import (
	"context"

	"subscriptions_service/internal/sql"

	"github.com/jackc/pgx/v5"
)

type SubscriptionService struct {
	conn *pgx.Conn
}

func NewSubscriptionService(conn *pgx.Conn) *SubscriptionService {
	return &SubscriptionService{conn: conn}
}

func (s *SubscriptionService) Create(ctx context.Context, sub sql.Subscription) (sql.Subscription, error) {
	id, err := sql.CreateSubscription(ctx, s.conn, sub)
	if err != nil {
		return sql.Subscription{}, err
	}
	return sql.GetSubscription(ctx, s.conn, id)
}

func (s *SubscriptionService) Get(ctx context.Context, id int) (sql.Subscription, error) {
	return sql.GetSubscription(ctx, s.conn, id)
}

func (s *SubscriptionService) List(ctx context.Context, limit, offset int) ([]sql.Subscription, error) {
	return sql.GetAllSubscriptions(ctx, s.conn, limit, offset)
}

func (s *SubscriptionService) Update(ctx context.Context, id int, in sql.UpdateSubscriptionInput) (sql.Subscription, int64, error) {
	rows, err := sql.UpdateSubscription(ctx, s.conn, id, in)
	if err != nil || rows == 0 {
		return sql.Subscription{}, rows, err
	}
	sub, err := sql.GetSubscription(ctx, s.conn, id)
	return sub, rows, err
}

func (s *SubscriptionService) Delete(ctx context.Context, id int) (int64, error) {
	return sql.DeleteSubscription(ctx, s.conn, id)
}

func (s *SubscriptionService) TotalCost(ctx context.Context, startDate, endDate, userId, serviceName string) (int, error) {
	return sql.GetTotalSubscriptionsCost(ctx, s.conn, startDate, endDate, userId, serviceName)
}
