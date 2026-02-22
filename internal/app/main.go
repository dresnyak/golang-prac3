package app

import (
	"context"
	"log"
	"net/http"
	"time"

	"kbtu-prac3/internal/handler"
	_postgres "kbtu-prac3/internal/repository/_postgres"
	"kbtu-prac3/internal/repository"
	"kbtu-prac3/internal/usecase"
	"kbtu-prac3/pkg/modules"
)

func Run() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbConfig := initPostgreConfig()
	db := _postgres.NewPGXDialect(ctx, dbConfig)

	repos := repository.NewRepositories(db)
	uc := usecase.NewUserUsecase(repos)
	h := handler.NewUserHandler(uc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.HealthCheck)
	mux.HandleFunc("GET /users", h.GetUsers)
	mux.HandleFunc("GET /users/{id}", h.GetUserByID)
	mux.HandleFunc("POST /users", h.CreateUser)
	mux.HandleFunc("PUT /users/{id}", h.UpdateUser)
	mux.HandleFunc("DELETE /users/{id}", h.DeleteUser)

	wrapped := handler.LoggingMiddleware(handler.AuthMiddleware(mux))

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", wrapped))
}

func initPostgreConfig() *modules.PostgreConfig {
	return &modules.PostgreConfig{
		Host:        "localhost",
		Port:        "5432",
		Username:    "postgres",
		Password:    "postgres",
		DBName:      "mydb",
		SSLMode:     "disable",
		ExecTimeout: 5 * time.Second,
	}
}
