package handler

import (
	"ToDo-App/internal/service"
	"fmt"
	"net/http"
	"strconv"
)

type TodoHandler struct {
	todoService *service.TodoService
}

func (h *TodoHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks := h.todoService.ListTasks()
	fmt.Fprintf(w, "%v", tasks)
}

func (h *TodoHandler) FindTask(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		fmt.Fprintf(w, "%s", err)
		return
	}

	task, err := h.todoService.FindTask(id)
	if err != nil {
		fmt.Fprintf(w, "%s", err)
		return
	}

	fmt.Fprintf(w, "%v", task)
}

func (h *TodoHandler) CreateTask(w http.ResponseWriter, r *http.Request) {

}

func (h *TodoHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {

}

func (h *TodoHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		fmt.Fprintf(w, "%v", err)
		return
	}

	err = h.todoService.DeleteTask(id)
	if err != nil {
		fmt.Fprintf(w, "%v", err)
		return
	}

	fmt.Fprintf(w, "deleted")
}

func (h *TodoHandler) NewTodoHandler(todoService *service.TodoService) *TodoHandler {
	return &TodoHandler{
		todoService: todoService,
	}
}
