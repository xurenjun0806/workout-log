package workout

import (
	"time"
)

type SessionID string

type Session struct {
	ID        SessionID  `json:"id"`
	StartedAt time.Time  `json:"started_at" validate:"required"`
	EndedAt   *time.Time `json:"ended_at"`
	Items     []Item     `json:"items"`
	Tags      []Tag      `json:"tags"`
	Notes     string     `json:"notes"`
}

func NewWorkoutSession(startedAt time.Time, notes string, tags []Tag) (*Session, error) {
	var ws = Session{
		StartedAt: startedAt,
		Items:     []Item{},
		Notes:     notes,
		Tags:      tags,
	}
	return &ws, nil
}

func (ws *Session) AddItem(item Item) (*Session, error) {
	if !item.IsValid() {
		return ws, ErrInvalidWorkoutItem
	}

	ws.Items = append(ws.Items, item)
	return ws, nil
}
