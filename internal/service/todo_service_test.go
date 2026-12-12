package service

import (
	"ToDo-App/internal/entity"
	"testing"
)

func TestCreateTask(t *testing.T) {
	todo := CreateToDoService()

	task := entity.Task{
		ID:          1,
		Title:       "Test Task",
		Description: "This is a test task",
		Status:      true,
	}

	t.Run("creating task: ", func(t *testing.T) {
		err := todo.CreateTask(task)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})

	t.Run("check if task is created", func(t *testing.T) {
	})
}

func TestDeleteTask(t *testing.T) {
	todo := CreateToDoService()

	task := entity.Task{
		ID:          2,
		Title:       "Test delete Task",
		Description: "This is a test deletetask",
		Status:      false,
	}

	err := todo.CreateTask(task)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	t.Run("deleting existing task", func(t *testing.T) {
		err = todo.DeleteTask(2)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}
	})

	t.Run("deleting not existing task", func(t *testing.T) {
		err = todo.DeleteTask(999)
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

	t.Run("list all tasks")

	err := todo.ListTasks()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestFindTask(t *testing.T) {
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

	t.Run("find task: ", func(t *testing.T) {
		foundTask, err := todo.FindTask(1)
		if err != nil {
			t.Errorf("Expected no error, got %v", err)
		}

		if foundTask.ID != 1 {
			t.Errorf("Expected task with ID 1, got %v", foundTask.ID)
		}
	})

	t.Run("find not existing task: ", func(t *testing.T) {
		foundTask, err := todo.FindTask(999)
		if err == nil {
			t.Errorf("Error Expected, got %v", err)
		}
		if foundTask.ID == 999 {
			t.Errorf("Error expected, got %v", err)
		}
	})
}
