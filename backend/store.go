package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

var ErrTaskNotFound = errors.New("tarefa não encontrada")

// TaskStore guarda as tarefas em memória e, se filePath estiver definido,
// salva uma cópia em um arquivo JSON a cada alteração.
type TaskStore struct {
	mu       sync.RWMutex
	tasks    map[string]Task
	filePath string
}

// NewTaskStore cria o armazenamento e carrega o arquivo JSON, se existir.
func NewTaskStore(filePath string) (*TaskStore, error) {
	s := &TaskStore{tasks: make(map[string]Task), filePath: filePath}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

// List devolve as tarefas ordenadas pela data de criação.
func (s *TaskStore) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		list = append(list, t)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt.Before(list[j].CreatedAt)
	})
	return list
}

// Create adiciona uma nova tarefa.
func (s *TaskStore) Create(in TaskInput) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	task := Task{
		ID:          newID(),
		Title:       in.Title,
		Description: in.Description,
		Status:      in.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.tasks[task.ID] = task
	return task, s.save()
}

// Update altera título, descrição e status de uma tarefa existente.
func (s *TaskStore) Update(id string, in TaskInput) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[id]
	if !ok {
		return Task{}, ErrTaskNotFound
	}
	task.Title = in.Title
	task.Description = in.Description
	task.Status = in.Status
	task.UpdatedAt = time.Now().UTC()
	s.tasks[id] = task
	return task, s.save()
}

// Delete remove uma tarefa.
func (s *TaskStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return ErrTaskNotFound
	}
	delete(s.tasks, id)
	return s.save()
}

// load lê o arquivo JSON. Se ele ainda não existir, começa vazio.
func (s *TaskStore) load() error {
	if s.filePath == "" {
		return nil
	}
	data, err := os.ReadFile(s.filePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var list []Task
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	for _, t := range list {
		s.tasks[t.ID] = t
	}
	return nil
}

// save grava todas as tarefas no arquivo JSON (chamado com o lock já ativo).
func (s *TaskStore) save() error {
	if s.filePath == "" {
		return nil
	}
	list := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		list = append(list, t)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.filePath, data, 0o644)
}

// newID gera um identificador aleatório de 16 caracteres.
func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}