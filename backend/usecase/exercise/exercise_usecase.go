package exercise

import (
	"context"

	"github.com/xurenjun0806/workout-log/backend/domain/aggregates/exercise"
)

const (
	defaultFetchLimit = 50
)

type Repository interface {
	Create(ctx context.Context, e *exercise.Exercise) error
	Fetch(ctx context.Context, limit int64) ([]exercise.Exercise, error)
	GetByID(ctx context.Context, id exercise.ID) (exercise.Exercise, error)
	Delete(ctx context.Context, id exercise.ID) error
}

type UseCase struct {
	repository Repository
}

func NewUseCase(repository Repository) *UseCase {
	return &UseCase{
		repository: repository,
	}
}

func (u *UseCase) Fetch(ctx context.Context, inputLimit *int64) ([]exercise.Exercise, error) {
	var limit int64
	if inputLimit == nil {
		limit = defaultFetchLimit
	} else {
		limit = *inputLimit
	}

	exercises, err := u.repository.Fetch(ctx, limit)
	if err != nil {
		return nil, err
	}

	return exercises, nil
}

func (u *UseCase) GetByID(ctx context.Context, id string) (exercise.Exercise, error) {
	e, err := u.repository.GetByID(ctx, exercise.ID(id))
	if err != nil {
		return exercise.Exercise{}, err
	}
	return e, nil
}

func (u *UseCase) CreateExercise(ctx context.Context, name string, bodyPart string, description string) (exercise.Exercise, error) {
	e, err := exercise.NewExercise(name, bodyPart, description)
	if err != nil {
		return exercise.Exercise{}, err
	}

	err = u.repository.Create(ctx, e)
	if err != nil {
		return exercise.Exercise{}, err
	}

	return *e, nil
}

func (u *UseCase) Delete(ctx context.Context, id string) error {
	if err := u.repository.Delete(ctx, exercise.ID(id)); err != nil {
		return err
	}
	return nil
}
