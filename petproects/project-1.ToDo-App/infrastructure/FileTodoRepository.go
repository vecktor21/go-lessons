package infrastructure

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"todo-app/domain"
)

type FileTodoRepository struct {
	basePath string
	mu       sync.Mutex
}

func NewFileTodoRepository(basePath string) *FileTodoRepository {
	return &FileTodoRepository{
		basePath: basePath,
	}
}

func (r *FileTodoRepository) CreateTodo(todo *domain.Todo) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entries, err := os.ReadDir(r.basePath)
	if err != nil {
		log.Fatal(err)
	}
	var maxId int64
	maxId = 0
	for _, entry := range entries {
		var id int64
		fmt.Sscanf(entry.Name(), "%d.json", &id)
		if id > maxId {
			maxId = id
		}
	}
	todo.Id = maxId + 1

	todoJson, err := json.Marshal(todo)

	if err != nil {
		log.Fatal(err)
	}

	newFilePath := fmt.Sprintf("%s/%d.json", r.basePath, todo.Id)
	newFile, err := os.Create(newFilePath)

	if err != nil {
		log.Fatal(err)
	}
	defer newFile.Close()

	resByte, err := newFile.Write(todoJson)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("written %d bytes\n", resByte)

}
func (r *FileTodoRepository) GetTodoById(id int64) domain.Todo {
	r.mu.Lock()
	defer r.mu.Unlock()

	filePath := fmt.Sprintf("%s/%d.json", r.basePath, id)
	file, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}

	var todo domain.Todo
	json.Unmarshal(file, &todo)
	return todo

}
func (r *FileTodoRepository) GetAllTodos() []domain.Todo {

	r.mu.Lock()
	defer r.mu.Unlock()
	entries, err := os.ReadDir(r.basePath)
	if err != nil {
		log.Fatal(err)
	}
	var todos []domain.Todo
	for _, entry := range entries {
		if !entry.IsDir() {
			filePath := fmt.Sprintf("%s/%s", r.basePath, entry.Name())
			data, err := os.ReadFile(filePath)
			if err != nil {
				log.Fatal(err)
			}
			var todo domain.Todo
			json.Unmarshal(data, &todo)
			todos = append(todos, todo)
		}
	}
	return todos

}
func (r *FileTodoRepository) DeleteTodo(id int64) {

	r.mu.Lock()
	defer r.mu.Unlock()

	filepath := fmt.Sprintf("%s/%d.json", r.basePath, id)

	_, err := os.Stat(filepath)
	if !os.IsNotExist(err) {
		os.Remove(filepath)
	}

}
func (r *FileTodoRepository) UpdateTodo(todo *domain.Todo) {

	r.mu.Lock()
	defer r.mu.Unlock()
	filepath := fmt.Sprintf("%s/%d.json", r.basePath, todo.Id)

	_, err := os.Stat(filepath)
	if os.IsNotExist(err) {
		log.Fatal(err)
	}

	todoJson, err := json.Marshal(todo)

	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile(filepath, todoJson, 0644)
	if err != nil {
		log.Fatal(err)
	}
}
