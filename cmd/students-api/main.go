package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dariinda/students-api/internal/config"
	"github.com/dariinda/students-api/internal/http/handlers/student"
	"github.com/dariinda/students-api/internal/storage/sqlite"
)

func main() {

	// load config file
	cfg := config.MustLoad()

	// database setup
	storage , err := sqlite.New(cfg)
	if err!=nil{
		log.Fatal(err)
	}

	slog.Info("storage initialized" , slog.String("env", cfg.Env),slog.String("version","1.00"))

	// setup router
	router := http.NewServeMux()
	router.HandleFunc("POST /api/students",student.New(storage))
	router.HandleFunc("GET /api/students/{id}", student.GetById(storage))

	// setup server
	server := http.Server{
		Addr: cfg.HTTPServer.Address,
		Handler: router,
	}
	slog.Info("Server started", slog.String("address:",cfg.HTTPServer.Address))

	done := make(chan os.Signal,1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func(){
		err := server.ListenAndServe()  // it is blocking
		if err!=nil{
			log.Fatal("Failed to start the server")
		}
	}()

	<-done

	slog.Info("Shutting down the server")

	ctx, cancel :=context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	errs := server.Shutdown(ctx)
	if errs!=nil{
		slog.Error("Failed to shutdown the server", slog.String("Error", errs.Error()))
	}

	slog.Info("Server shut down successfully")
	
}