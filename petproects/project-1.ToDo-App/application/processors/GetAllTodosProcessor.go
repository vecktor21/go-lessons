package processors

import (
	"fmt"
	"todo-app/domain/interfaces"
)

type GetAllTodosProcessor struct {
	r interfaces.ITodoRepository
}

func NewGetAllTodosProcessor(rep interfaces.ITodoRepository) *GetAllTodosProcessor {
	return &GetAllTodosProcessor{r: rep}
}

func (p *GetAllTodosProcessor) Process(ch chan struct{}) {

	todos := p.r.GetAllTodos()

	for _, todo := range todos {
		fmt.Printf("%d) Task: %s\n", todo.Id, todo.Text)
		fmt.Printf("due: %s\n", todo.Due.Format("2026-01-02 15:04:05"))
		fmt.Printf("created: %s\n", todo.Created.Format("2026-01-02 15:04:05"))
		fmt.Printf("finished: %t\n", todo.Done)
	}

	ch <- struct{}{}
}

func (p *GetAllTodosProcessor) CliDescription() string {
	return fmt.Sprintf("write %s to view all tasks", p.CliCommand())
}
func (p *GetAllTodosProcessor) CliCommand() string {
	return "get-all"
}
func (p *GetAllTodosProcessor) ShouldProcess(command string) bool {
	return p.CliCommand() == command
}
