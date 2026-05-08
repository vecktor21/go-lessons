package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"todo-app/application"
	"todo-app/application/processors"
	"todo-app/domain/interfaces"
	"todo-app/infrastructure"
)

type App struct {
	factories []application.ProcessorFactory
}

func NewApp(basePath string) App {
	return App{
		factories: []application.ProcessorFactory{
			func() interfaces.ICommandProcessor {
				return processors.NewCreateTodoProcessor(infrastructure.NewFileTodoRepository(basePath))
			},
			func() interfaces.ICommandProcessor {
				return processors.NewGetAllTodosProcessor(infrastructure.NewFileTodoRepository(basePath))
			},
		},
	}
}

func (a App) Run() {
	fmt.Println("Welcome")
	scanner := bufio.NewReader(os.Stdin)
	mainCh := make(chan struct{})
	for {
		processors := make([]interfaces.ICommandProcessor, len(a.factories))

		for i, f := range a.factories {
			processors[i] = f()
		}

		fmt.Println("Choose command:")
		for i, p := range processors {
			fmt.Printf("%d) %v\n", i+1, p.CliDescription())
		}
		fmt.Println("0) exit ")
		command, _ := scanner.ReadString('\n')

		command = strings.TrimSpace(command)

		if command == "exit" {
			break
		}
		for _, p := range processors {
			if p.ShouldProcess(command) {
				go p.Process(mainCh)
				<-mainCh
			}
		}
	}
}
