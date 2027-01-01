package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/CuriosityShop/order-service/internal/database/postgres"
	"github.com/CuriosityShop/order-service/internal/repository/postgres"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hi there ывыssss, I love %s!", r.URL.Path[1:])
}

func main() {
	ctx := context.Background()

	pool, connErr := postgres.NewPostgres(ctx, postgres.DBConfig{
		Host:     os.Getenv("ORDER_DB_HOST"),
		Port:     os.Getenv("ORDER_DB_PORT"),
		User:     os.Getenv("ORDER_DB_USER"),
		Password: os.Getenv("ORDER_DB_PASSWORD"),
		Database: os.Getenv("ORDER_DB_NAME"),
	})

	if connErr != nil {
		log.Fatal(connErr)
	}

	defer pool.Close()

	orderRepository := repository.NewOrderRepository(pool)
	orderRepository.CreateOrder()

	http.HandleFunc("/", handler)

	log.Fatal(http.ListenAndServe(":", nil))
}
