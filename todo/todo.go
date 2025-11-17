package todo

import (
	"context"
	"errors"
)

type Todo struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	IsComplete bool   `json:"isComplete"`
}

type Repository interface {
	Add(ctx context.Context, todo Todo) error
	List(ctx context.Context) ([]Todo, error)
	Complete(ctx context.Context, id string) error
}

var ErrNotFound = errors.New("todo not found")
