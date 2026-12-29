package router

import (
	"ToDo-App/internal/handler"
	"net/http"
)

func NewRouter(todoHandler *handler.TodoHandler) *http.ServeMux {
	router := http.NewServeMux()

	router.HandleFunc("GET /todos", todoHandler.ListTasks)
	router.HandleFunc("GET /todos/{id}", todoHandler.FindTask)

	router.HandleFunc("POST /todos", todoHandler.CreateTask)

	router.HandleFunc("PATCH /todos/{id}", todoHandler.UpdateTask)

	router.HandleFunc("DELETE /todos/{id}", todoHandler.DeleteTask)

	return router
}
