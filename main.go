package main

import (
	"github.com/rafidoth/onlyexams/config"
	"github.com/rafidoth/onlyexams/db"
	"github.com/rafidoth/onlyexams/handlers"
	"github.com/rafidoth/onlyexams/logger"
	"github.com/rafidoth/onlyexams/store"
)

func main() {
	// logger setup
	// logger.CreateLogger()
	// logger.Info("OnlyExam is starting .....")

	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Errf("problem loading env vars : %v", err)
	}

	db, err := db.NewDatabase(cfg)
	if err != nil {
		logger.Errf("unable to configure db : %v", err)
	}

	store := store.NewStore(db.GetPgxPool())
	handler := handlers.NewHandler(store)
	application := NewServer(handler)
	application.Start(cfg.Port)

}
