package main

import (
	"errors"
	"strings"
	"time"
)

// Status representa a coluna do Kanban em que a tarefa está
type Status string

const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

// IsValid informa se o status é uma das três colunas fixas
func (s Status) IsValid() bool {
	switch s {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	}
	return false
}

// Task é a entidade principal do sistema
type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// TaskInput é o corpo aceito em POST e PUT /tasks
type TaskInput struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      Status `json:"status"`
}

var (
	ErrTitleRequired = errors.New("o título é obrigatório")
	ErrInvalidStatus = errors.New("status inválido: use todo, in_progress ou done")
)

// Normalize remove espaços extras e aplica o status padrão
func (in *TaskInput) Normalize() {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	if in.Status == "" {
		in.Status = StatusTodo
	}
}

// Validate aplica as regras básicas do desafio
func (in TaskInput) Validate() error {
	if in.Title == "" {
		return ErrTitleRequired
	}
	if !in.Status.IsValid() {
		return ErrInvalidStatus
	}
	return nil
}
