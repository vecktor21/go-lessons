package processors

import (
	"bufio"
	"fmt"
	"os"
	"time"
	"todo-app/domain"
	"todo-app/domain/interfaces"
)

type CreateTodoProcessor struct {
	r interfaces.ITodoRepository
}

func NewCreateTodoProcessor(rep interfaces.ITodoRepository) *CreateTodoProcessor {
	return &CreateTodoProcessor{r: rep}
}

func (p *CreateTodoProcessor) Process(ch chan struct{}) {

	scanner := bufio.NewScanner(os.Stdin)
	var todo domain.Todo
	fmt.Println("Write todo task:")
	scanner.Scan()
	todo.Text = scanner.Text()
	fmt.Println("Write due date in format 'yyyy-mm-dd hh:mm:ss':")
	var inputDue string
	scanner.Scan()
	inputDue = scanner.Text()
	dueTime, err := time.Parse("2006-01-02 15:04:05", inputDue)
	if err != nil {
		for err != nil {
			fmt.Println("it seems due time is in wrong format, try again using this format: 'yyyy-mm-dd hh:mm:ss'")
			fmt.Scanln(&inputDue)
			dueTime, err = time.Parse("2006-01-02 15:04:05", inputDue)
		}
	}
	todo.Due = dueTime
	todo.Done = false
	todo.Created = time.Now()

	p.r.CreateTodo(&todo)

	fmt.Printf("Created todo %d, due %s", todo.Id, todo.Due)

	ch <- struct{}{}
}

func (p *CreateTodoProcessor) CliDescription() string {
	return fmt.Sprintf("write %s to create new task", p.CliCommand())
}
func (p *CreateTodoProcessor) CliCommand() string {
	return "create-task"
}
func (p *CreateTodoProcessor) ShouldProcess(command string) bool {
	return p.CliCommand() == command
}
