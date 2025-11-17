package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/GuyOz5252/todo-cli/todo"
)

type fileRepository struct {
	path  string
	mutex sync.Mutex
}

func CreateRepository(path string) (*fileRepository, error) {
	if path == "" {
		return nil, errors.New("file repository path cannot be empty")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create repository directory: %w", err)
	}

	r := &fileRepository{path: path}
	if err := r.bootstrap(); err != nil {
		return nil, err
	}

	return r, nil
}

func (repository *fileRepository) Add(ctx context.Context, t todo.Todo) error {
	return repository.updateStore(func(todos []todo.Todo) ([]todo.Todo, error) {
		return append(todos, t), nil
	})
}

func (repository *fileRepository) List(ctx context.Context) ([]todo.Todo, error) {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()

	todos, err := repository.readTodos()
	if err != nil {
		return nil, err
	}

	return append([]todo.Todo(nil), todos...), nil
}

func (repository *fileRepository) Complete(ctx context.Context, id string) error {
	return repository.updateStore(func(todos []todo.Todo) ([]todo.Todo, error) {
		for i := range todos {
			if todos[i].ID == id {
				todos[i].IsComplete = true
				return todos, nil
			}
		}
		return nil, todo.ErrNotFound
	})
}

func (repository *fileRepository) bootstrap() error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()

	if _, err := os.Stat(repository.path); errors.Is(err, os.ErrNotExist) {
		return os.WriteFile(repository.path, []byte("[]"), 0o600)
	}

	return nil
}

func (repository *fileRepository) updateStore(mutator func([]todo.Todo) ([]todo.Todo, error)) error {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()

	todos, err := repository.readTodos()
	if err != nil {
		return err
	}

	updated, err := mutator(todos)
	if err != nil {
		return err
	}

	if updated == nil {
		return nil
	}

	return repository.writeTodos(updated)
}

func (repository *fileRepository) readTodos() ([]todo.Todo, error) {
	raw, err := os.ReadFile(repository.path)
	if err != nil {
		return nil, fmt.Errorf("read todos: %w", err)
	}

	var todos []todo.Todo
	if err := json.Unmarshal(raw, &todos); err != nil {
		return nil, fmt.Errorf("decode todos: %w", err)
	}

	return todos, nil
}

func (repository *fileRepository) writeTodos(todos []todo.Todo) error {
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return fmt.Errorf("encode todos: %w", err)
	}

	return os.WriteFile(repository.path, data, 0o600)
}
