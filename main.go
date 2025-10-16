package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/QuackNotQuack/final-project/pkg/db"
	"github.com/QuackNotQuack/final-project/pkg/server"
)

func main() {
	// Resolve DB path: TODO_DBFILE or default "scheduler.db"
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	// Initialize database (create schema on first run)
	if err := db.Init(dbFile); err != nil {
		log.Fatal("db.Init:", err)
	}
	defer db.Close()

	// Start HTTP server in background
	go func() {
		if err := server.Run(); err != nil {
			log.Fatal(err)
		}
	}()

	// Block until termination signal (Ctrl+C)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
