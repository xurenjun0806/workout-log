package workout

import (
	"github.com/xurenjun0806/workout-log/backend/domain/aggregates/exercise"
)

type ItemID string

func (wi ItemID) HasId() bool {
	return wi != ""
}

type Item struct {
	ID         ItemID      `json:"id"`
	ExerciseID exercise.ID `json:"exercise_id" validate:"required"`
	Position   int         `json:"position" validate:"required"`
	Sets       []Set       `json:"sets"`
}

func NewWorkoutItem(exerciseID exercise.ID, position int) (*Item, error) {
	var wi Item = Item{
		ExerciseID: exerciseID,
		Position:   position,
		Sets:       []Set{},
	}
	if !wi.IsValid() {
		return nil, ErrInvalidWorkoutItem
	}
	return &wi, nil
}

func (wi *Item) IsNew() bool {
	return !wi.ID.HasId()
}

func (wi *Item) IsValid() bool {
	if wi == nil {
		return false
	}
	if !wi.ExerciseID.HasId() {
		return false
	}
	return true
}

func (wi *Item) AddSet(set Set) (*Item, error) {
	if !wi.IsValid() {
		return wi, ErrInvalidWorkoutItem
	}
	if !set.IsValid() {
		return wi, ErrInvalidSet
	}
	wi.Sets = append(wi.Sets, set)
	return wi, nil
}
