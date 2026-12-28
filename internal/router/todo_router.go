package router

import (
	"ToDo-App/internal/handler"
	"net/http"
)

func NewRouter() *http.ServeMux {
	router := http.NewServeMux()

	router.HandleFunc("GET /todos", handler.Hello)
	router.HandleFunc("GET /todos/{id}", handler.Hello)

	router.HandleFunc("POST /todos", handler.Hello)

	router.HandleFunc("PATCH /todos/{id}", handler.Hello)

	router.HandleFunc("DELETE /todos/{id}", handler.Hello)

	return router
}
