package main

import (
	"context"
	"errors"

	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"urlshortner/internal/cache"
	"urlshortner/internal/handlers"
	"urlshortner/internal/storage"

	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading env values")
	}

	db, err := storage.CreateDatabase()
	if err != nil {
		log.Panic("Couldn't create table: ", err)
	}
	defer db.Db.Close()

	hash := storage.InitializeHash()
	ctx := context.Background()

	// Redis Server
	rdb, err := cache.NewRedisClient(ctx)
	if err != nil {
		log.Println(err.Error())
	}
	if rdb != nil {
		defer rdb.Close()
	}

	router := http.NewServeMux()
	router.HandleFunc("GET /", handlers.Ui())
	router.HandleFunc("POST /shorten", handlers.Shorten(db, rdb, hash))
	router.HandleFunc("GET /r/{id}", handlers.Revert(db, rdb, hash))

	server := http.Server{
		Addr:    "localhost:5053",
		Handler: router,
	}

	done := make(chan os.Signal, 1) // Channel to wait for signal

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	// Graceful Shutdown
	go func() {
		log.Println("Listening at : localhost:5053")
		err := server.ListenAndServe()

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("failed to start server", err)
		}
	}()

	// Blocks until signal arrives
	<-done

	slog.Info("shutting down the server")

	// Create timeout context for in-flight requests
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Server Shutdown
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("failed to shutdown server", slog.String("error: ", err.Error()))
	}
	slog.Info("server shutdown successfully!")

}
