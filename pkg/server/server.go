package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
)

func StartServer(ctx context.Context, conn *pgx.Conn) error {
	router := mux.NewRouter()

	router.Path("/subscriptions").Methods("POST").HandlerFunc(HandleCreateSubscription(ctx, conn))
	router.Path("/subscriptions/total").Methods("GET").HandlerFunc(HandleGetTotalSubscriptionsCost(ctx, conn))
	router.Path("/subscriptions/{id}").Methods("GET").HandlerFunc(HandleGetSubscription(ctx, conn))
	router.Path("/subscriptions").Methods("GET").HandlerFunc(HandleGetAllSubscriptions(ctx, conn))
	router.Path("/subscriptions/{id}").Methods("PATCH").HandlerFunc(HandleChangeStartDate(ctx, conn))
	router.Path("/subscriptions/{id}").Methods("DELETE").HandlerFunc(HandleDeleteSubscription(ctx, conn))

	if err := http.ListenAndServe(":8081", router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}

	return nil
}
