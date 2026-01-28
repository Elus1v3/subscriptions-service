package main

import (
	"context"
	"log"
	"subscriptions_service/pkg/server"
	"subscriptions_service/pkg/sql"
)

func main() {
	ctx := context.Background()
	conn, err := sql.CreateConnection(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	if err := server.StartServer(ctx, conn); err != nil {
		log.Fatal(err)
	}
}
