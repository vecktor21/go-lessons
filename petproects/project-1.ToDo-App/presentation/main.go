package main

import (
	"log"
	"os"
	"path/filepath"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	todosPath := filepath.Join(dir, "todos")

	app := NewApp(todosPath)

	app.Run()
}
