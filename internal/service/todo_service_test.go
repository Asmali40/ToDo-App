package service

import (
	"ToDo-App/internal/entity"
	"testing"
)

func TestCreateTask(t *testing.T) {
	t.Run("creating task: ", func(t *testing.T) {
		todo := CreateToDoService()

		task := entity.Task{
			ID:          1,
			Title:       "Test Task",
			Description: "This is a test task",
			Status:      true,
		}

		err := todo.CreateTask(task)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})

	t.Run("check if task is created", func(t *testing.T) {
		todo := CreateToDoService()

		task := entity.Task{
			ID:          1,
			Title:       "Test Task",
			Description: "This is a test task",
			Status:      true,
		}

		err := todo.CreateTask(task)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		task, err = todo.FindTask(1)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		} else if task.ID != 1 {
			t.Errorf("Expected no error, got %d", task.ID)
		} else if task.Title != "Test Task" {
			t.Errorf("Expected no error, got %s", task.Title)
		}
	})

	t.Run("create task with existing id", func(t *testing.T) {
		todo := CreateToDoService()

		task := entity.Task{
			ID:          1,
			Title:       "Test Task",
			Description: "This is a test task",
			Status:      true,
		}

		task2 := entity.Task{
			ID:          1,
			Title:       "Test Task 2",
			Description: "This is a second test task",
			Status:      false,
		}

		err := todo.CreateTask(task)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		err = todo.CreateTask(task2)
		if err == nil {
			t.Error("Expected an error when creating a task with an existing ID")
		}
	})
}

func TestDeleteTask(t *testing.T) {
	t.Run("delete existing task", func(t *testing.T) {
		todo := CreateToDoService()

		task := entity.Task{
			ID:          1,
			Title:       "Test delete Task",
			Description: "This is a test deletetask",
			Status:      false,
		}

		err := todo.CreateTask(task)
		if err != nil {
			t.Errorf("Expected no errors, got %v", err)
		}

		task, err = todo.FindTask(task.ID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		} else if task.ID != 1 {
			t.Errorf("Expected no error, got %d", task.ID)
		} else if task.Title != "Test delete Task" {
			t.Errorf("Expected no error, got %s", task.Title)
		}

		err = todo.DeleteTask(1)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})

	t.Run("check if deleted", func(t *testing.T) {
		todo := CreateToDoService()

		task := entity.Task{
			ID:          1,
			Title:       "Test delete Task",
			Description: "This is a test deletetask",
			Status:      false,
		}

		err := todo.CreateTask(task)
		if err != nil {
			t.Errorf("Expected no errors, got %v", err)
		}

		task, err = todo.FindTask(task.ID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		} else if task.ID != 1 {
			t.Errorf("Expected no error, got %d", task.ID)
		} else if task.Title != "Test delete Task" {
			t.Errorf("Expected no error, got %s", task.Title)
		}

		err = todo.DeleteTask(1)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		task, err = todo.FindTask(1)
		if err == nil {
			t.Errorf("Expected error, got %d", task.ID)
		}
	})

	t.Run("delete not existing task", func(t *testing.T) {
		todo := CreateToDoService()

		task := entity.Task{
			ID:          1,
			Title:       "Test delete Task",
			Description: "This is a test deletetask",
			Status:      false,
		}

		err := todo.CreateTask(task)
		if err != nil {
			t.Errorf("Expected no errors, got %v", err)
		}

		task, err = todo.FindTask(task.ID)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		} else if task.ID != 1 {
			t.Errorf("Expected no error, got %d", task.ID)
		} else if task.Title != "Test delete Task" {
			t.Errorf("Expected no error, got %s", task.Title)
		}

		err = todo.DeleteTask(2)
		if err == nil {
			t.Errorf("Expected error, got %v", err)
		}
	})
}

func TestListTask(t *testing.T) {
	todo := CreateToDoService()

	todo.CreateTask(entity.Task{
		ID:          3,
		Title:       "Test list Task",
		Description: "This is a test list task",
		Status:      false,
	})
	todo.CreateTask(entity.Task{
		ID:          4,
		Title:       "Test list Task 2",
		Description: "This is a test list task 2",
		Status:      true,
	})
	todo.CreateTask(entity.Task{
		ID:          5,
		Title:       "Test list Task 3",
		Description: "This is a test list task 3",
		Status:      false,
	})

	err := todo.ListTasks()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestFindTask(t *testing.T) {
	t.Run("find task", func(t *testing.T) {
		todo := CreateToDoService()

		task := entity.Task{
			ID:          1,
			Title:       "Test Task",
			Description: "This is a test task",
			Status:      true,
		}

		err := todo.CreateTask(task)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		foundTask, err := todo.FindTask(1)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if foundTask.ID != 1 {
			t.Errorf("Expected task with ID 1, got %v", foundTask.ID)
		}
	})

	t.Run("find not existing task: ", func(t *testing.T) {
		todo := CreateToDoService()

		task := entity.Task{
			ID:          1,
			Title:       "Test Task",
			Description: "This is a test task",
			Status:      true,
		}

		err := todo.CreateTask(task)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		_, err = todo.FindTask(999)
		if err == nil {
			t.Errorf("Expected error, got nil")
		}

	})
}
