package repository

import (
	"context"
	"errors"
	"testing"

	"task-manager/db"
	"task-manager/todo"
)

func TestTaskRepository_CreateAndGetTask(t *testing.T) {
	database, err := db.NewPostgres()
	if err != nil {
		t.Fatalf("connect to database: %v", err)
	}
	defer database.Close()

	repository := NewTaskRepository(database)
	ctx := context.Background()

	createdTask := todo.NewTask(
		"test repository task",
		"test repository description",
	)

	task, err := repository.CreateTask(ctx, createdTask)
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	if task.ID == 0 {
		t.Fatal("expected task ID to be set")
	}

	foundTask, err := repository.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("get task: %v", err)
	}

	if foundTask.ID != task.ID {
		t.Fatalf("expected ID %d, got %d", task.ID, foundTask.ID)
	}

	if foundTask.Title != task.Title {
		t.Fatalf("expected title %q, got %q", task.Title, foundTask.Title)
	}

	if foundTask.Description != task.Description {
		t.Fatalf("expected description %q, got %q", task.Description, foundTask.Description)
	}

	if foundTask.Completed != task.Completed {
		t.Fatalf("expected completed %v, got %v", task.Completed, foundTask.Completed)
	}
}

func TestTaskRepository_CompleteAndUncompleteTask(t *testing.T) {
	database, err := db.NewPostgres()
	if err != nil {
		t.Fatalf("connect to database: %v", err)
	}
	defer database.Close()

	repository := NewTaskRepository(database)
	ctx := context.Background()

	createdTask := todo.NewTask(
		"complete test task",
		"complete test description",
	)

	task, err := repository.CreateTask(ctx, createdTask)
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	if task.Completed {
		t.Fatal("expected new task to be uncompleted")
	}

	if task.CompletedAt != nil {
		t.Fatal("expected CompletedAt to be nil")
	}

	completedTask, err := repository.CompleteTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("complete task: %v", err)
	}

	if !completedTask.Completed {
		t.Fatal("expected task to be completed")
	}

	if completedTask.CompletedAt == nil {
		t.Fatal("expected CompletedAt to be set")
	}

	uncompletedTask, err := repository.UncompleteTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("uncomplete task: %v", err)
	}

	if uncompletedTask.Completed {
		t.Fatal("expected task to be uncompleted")
	}

	if uncompletedTask.CompletedAt != nil {
		t.Fatal("expected CompletedAt to be nil")
	}
}

func TestTaskRepository_ListTasks(t *testing.T) {
	database, err := db.NewPostgres()
	if err != nil {
		t.Fatalf("connect to database: %v", err)
	}
	defer database.Close()

	repository := NewTaskRepository(database)
	ctx := context.Background()

	task1 := todo.NewTask(
		"list task 1",
		"description 1",
	)

	task2 := todo.NewTask(
		"list task 2",
		"description 2",
	)

	createdTask1, err := repository.CreateTask(ctx, task1)
	if err != nil {
		t.Fatalf("create task 1: %v", err)
	}

	createdTask2, err := repository.CreateTask(ctx, task2)
	if err != nil {
		t.Fatalf("create task 2: %v", err)
	}

	tasks, err := repository.ListTasks(ctx)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}

	if len(tasks) < 2 {
		t.Fatalf("expected at least 2 tasks, got %d", len(tasks))
	}

	var foundTask1, foundTask2 bool

	for _, task := range tasks {
		if task.ID == createdTask1.ID {
			foundTask1 = true
		}

		if task.ID == createdTask2.ID {
			foundTask2 = true
		}
	}

	if !foundTask1 {
		t.Fatalf("task 1 with ID %d not found in list", createdTask1.ID)
	}

	if !foundTask2 {
		t.Fatalf("task 2 with ID %d not found in list", createdTask2.ID)
	}

	uncompletedTasks, err := repository.ListUncompletedTasks(ctx)
	if err != nil {
		t.Fatalf("list uncompleted tasks: %v", err)
	}

	if len(uncompletedTasks) < 2 {
		t.Fatalf("expected at least 2 uncompleted tasks, got %d", len(uncompletedTasks))
	}

	_, err = repository.CompleteTask(ctx, createdTask1.ID)
	if err != nil {
		t.Fatalf("complete task 1: %v", err)
	}

	uncompletedTasks, err = repository.ListUncompletedTasks(ctx)
	if err != nil {
		t.Fatalf("list uncompleted tasks after complete: %v", err)
	}

	for _, task := range uncompletedTasks {
		if task.ID == createdTask1.ID {
			t.Fatalf("completed task with ID %d found in uncompleted tasks", createdTask1.ID)
		}
	}

	foundTask2 = false

	for _, task := range uncompletedTasks {
		if task.ID == createdTask2.ID {
			foundTask2 = true
			break
		}
	}

	if !foundTask2 {
		t.Fatalf("uncompleted task 2 with ID %d not found", createdTask2.ID)
	}
}

func TestTaskRepository_DeleteTask(t *testing.T) {
	database, err := db.NewPostgres()
	if err != nil {
		t.Fatalf("connect to database: %v", err)
	}
	defer database.Close()

	repository := NewTaskRepository(database)
	ctx := context.Background()

	createdTask := todo.NewTask(
		"delete test task",
		"delete test description",
	)

	task, err := repository.CreateTask(ctx, createdTask)
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	err = repository.DeleteTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("delete task: %v", err)
	}

	_, err = repository.GetTask(ctx, task.ID)
	if !errors.Is(err, todo.ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound, got %v", err)
	}

	err = repository.DeleteTask(ctx, task.ID)
	if !errors.Is(err, todo.ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound when deleting non-existent task, got %v", err)
	}
}
