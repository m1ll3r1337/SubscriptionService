package main

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/m1ll3r1337/SubscriptionService/api"
	"github.com/m1ll3r1337/SubscriptionService/config"
	db "github.com/m1ll3r1337/SubscriptionService/db/sqlc"
	"log"
)

func main() {
	cfg, err := config.Load(".")
	if err != nil {
		log.Fatal("cannot load config:", err)
	}

	dbSource := fmt.Sprintf("postgresql://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.DbUser,
		cfg.DbPassword,
		cfg.DbHost,
		cfg.DbPort,
		cfg.DbName,
		cfg.DbSSLMode)
	dbpool, err := pgxpool.New(context.Background(), dbSource)
	if err != nil {
		log.Fatalf("Unable to create connection pool: %v\n", err)
	}

	defer dbpool.Close()
	store := db.NewSQLStore(dbpool)
	server := api.NewServer(store)

	err = server.Run(cfg.ServerAddress)
	if err != nil {
		log.Fatal(err)
	}
}
