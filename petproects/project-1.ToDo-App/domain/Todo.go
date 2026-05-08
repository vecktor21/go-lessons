package domain

import "time"

type Todo struct {
	Id      int64
	Text    string
	Created time.Time
	Due     time.Time
	Done    bool
}

func (t *Todo) UpdateText(text string) {
	t.Text = text
}

func (t *Todo) UpdateDue(due time.Time) {
	t.Due = due
}

func (t *Todo) MarkDone() {
	t.Done = true
}

func NewTodo(text string, due time.Time) Todo {
	return Todo{
		Text:    text,
		Due:     due,
		Done:    false,
		Created: time.Now(),
	}
}
