package router

import (
	"ToDo-App/internal/handler"
	"net/http"
)

func NewRouter() *http.ServeMux {
	router := http.NewServeMux()

	router.HandleFunc("GET /todos", handler.ListTasks)
	router.HandleFunc("GET /todos/{id}", handler.FindTask)

	router.HandleFunc("POST /todos", handler.CreateTask)

	router.HandleFunc("PATCH /todos/{id}", handler.UpdateTask)

	router.HandleFunc("DELETE /todos/{id}", handler.DeleteTask)

	return router
}
