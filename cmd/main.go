package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Anna-Moiseeva-3341/library/core/logger"
	"github.com/Anna-Moiseeva-3341/library/internal/repository"
	"github.com/Anna-Moiseeva-3341/library/internal/service/book"
	"github.com/Anna-Moiseeva-3341/library/internal/transport"

	"go.uber.org/zap"
)

func main() {
	log, err := logger.NewLogger("info")
	if err != nil {
		fmt.Println("failed to start logger:", err)
		return
	}

	log.Info("starting library app...")

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		log.Fatal("failed to find db url")
	}

	conn, err := repository.ConnectToDb(context.Background(), dbUrl)
	if err != nil {
		log.Fatal("db is not responding", zap.Error(err))
	}
	defer conn.Close()

	log.Info("successfully connected to db")

	repo := repository.NewBookRepository(conn)
	service := book.New(repo)
	handler := transport.NewHandler(service, log)
	router := http.NewServeMux()

	router.HandleFunc("POST /books", handler.HandleCreate)
	router.HandleFunc("PATCH /books/{id}", handler.HandleChangeIsRead)
	router.HandleFunc("GET /books/{id}", handler.HandleGet)
	router.HandleFunc("GET /books", handler.HandleListBooks)
	router.HandleFunc("DELETE /books/{id}", handler.HandleDelete)

	server := &http.Server{
		Addr:    ":9095",
		Handler: router,
	}

	go func() {
		log.Info("server is working on :9095")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("server failed", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("shutting down app")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("server was shut down", zap.Error(err))
	}
}
