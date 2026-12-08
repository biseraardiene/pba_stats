package game

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("game not found")

type Repository interface {
	List(context.Context) ([]Game, error)
	GetByID(context.Context, string) (Game, error)
}

// EmptyRepository is a placeholder until a persistent data source is selected.
type EmptyRepository struct{}

func (EmptyRepository) List(ctx context.Context) ([]Game, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []Game{}, nil
}

func (EmptyRepository) GetByID(ctx context.Context, _ string) (Game, error) {
	if err := ctx.Err(); err != nil {
		return Game{}, err
	}
	return Game{}, ErrNotFound
}
