package exercise

import (
	"time"
)

type ID string

func (wi ID) HasId() bool {
	return wi != ""
}

// Exercise Root
type Exercise struct {
	ID          ID
	Name        string
	BodyPart    string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewExercise(name string, bodyPart string, description string) (*Exercise, error) {
	if name == "" {
		return nil, ErrInvalidExerciseName
	}
	now := time.Now()
	return &Exercise{
		Name:        name,
		BodyPart:    bodyPart,
		Description: description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}
