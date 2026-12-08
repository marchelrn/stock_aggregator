package main

import (
	"context"
	"log"
	"time"

	"github.com/marchelrn/stock_api/config"
	"github.com/marchelrn/stock_api/internal/database"
	"github.com/marchelrn/stock_api/repository"
	"github.com/marchelrn/stock_api/service"
)

func main() {
	config.Load()
	db, pool := database.ConnectDB()
	defer pool.Close()
	repos := repository.New(db)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	if err := service.RecordPortfolioSession(ctx, time.Now(), repos.Performance, service.ImplYahooService(repos.Yahoo)); err != nil {
		log.Fatal(err)
	}
}
