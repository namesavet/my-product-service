package main

import (
	"context"
	"log"
	"my-product-service/config"
	"my-product-service/handler"
	"my-product-service/repository/postgres"
	"my-product-service/service"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	conf, err := config.Load()
	if err != nil {
		log.Fatalf("cannot load config: %v", err)
	}

	db, err := pgxpool.New(context.Background(), conf.Postgres.DSN)
	if err != nil {
		log.Fatalf("cannot connect to postgres: %v", err)
	}
	defer db.Close()

	repo := postgres.NewProductRepository(db)
	svc := service.NewProductService(repo)
	h := handler.NewProductHandler(svc)
	router := handler.NewRouter(h)

	log.Printf("server running on :%s, swagger at /api-docs/index.html", conf.Port)
	if err := http.ListenAndServe(":"+conf.Port, router); err != nil {
		log.Fatal(err)
	}
}
