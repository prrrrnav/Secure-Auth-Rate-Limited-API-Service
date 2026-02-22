package server

import (
	"Gold-start/internal/database"
	"Gold-start/internal/handlers"
	"net/http"
	"database/sql"
)

type Server struct {
	mux *http.ServeMux
	db  *sql.DB
}
type UserHandler struct {
	DB *sql.DB
}

func NewServer() *Server {

	db, err := database.NewPostgres()
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()

	userHandler := handlers.NewUserHandler(db)

	mux.HandleFunc("/health", handlers.HealthHandler)
	mux.HandleFunc("/login", userHandler.Login)

	mux.HandleFunc("/user", userHandler.CreateUser)

	return &Server{
		mux: mux,
	}
}

func (s *Server) Start(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}
