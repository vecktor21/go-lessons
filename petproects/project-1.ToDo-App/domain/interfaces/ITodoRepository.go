package interfaces

import "todo-app/domain"

type ITodoRepository interface {
	CreateTodo(todo *domain.Todo)
	GetTodoById(id int64) domain.Todo
	GetAllTodos() []domain.Todo
	DeleteTodo(id int64)
	UpdateTodo(todo *domain.Todo)
}
