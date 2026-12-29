package main

import (
	"ToDo-App/internal"
	"ToDo-App/internal/handler"
	"ToDo-App/internal/router"
	"ToDo-App/internal/service"
	"net/http"
)

func main() {
	todoService := service.CreateToDoService()
	todoHandler := handler.NewTodoHandler(todoService)

	internal.PrintBanner()
	mux := router.NewRouter(todoHandler)
	http.ListenAndServe(":8080", mux)
}
