package workout

import (
	"context"
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/xurenjun0806/workout-log/backend/domain/aggregates/workout"
	"github.com/xurenjun0806/workout-log/backend/interfaces/rest"
)

type UseCase interface {
	Fetch(ctx context.Context, limit int64) ([]workout.Session, string, error)
	GetByID(ctx context.Context, id string) (workout.Session, error)
	Save(context.Context, *workout.Session) error
	Delete(ctx context.Context, id string) error
}

type Handler struct {
	useCase UseCase
}

func NewWorkoutHandler(e *echo.Echo, useCase UseCase) {
	handler := &Handler{useCase: useCase}
	e.POST("/workout", handler.Save)
	//e.GET("/workout", handler.Fetch)
	e.GET("/workout/:id", handler.GetById)
	e.DELETE("/workout/:id", handler.Delete)
}

func (w *Handler) Save(c echo.Context) error {
	ws := new(workout.Session)
	if err := c.Bind(ws); err != nil {
		return err
	}

	ctx := c.Request().Context()
	err := w.useCase.Save(ctx, ws)
	if err != nil {
		return c.JSON(getStatusCode(err), rest.ResponseError{Message: err.Error()})
	}

	return c.JSON(http.StatusCreated, ws)
}

func (w *Handler) GetById(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()
	ws, err := w.useCase.GetByID(ctx, id)
	if err != nil {
		return c.JSON(getStatusCode(err), rest.ResponseError{Message: err.Error()})
	}

	return c.JSON(http.StatusOK, ws)
}

func (w *Handler) Delete(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()
	err := w.useCase.Delete(ctx, id)
	if err != nil {
		return c.JSON(getStatusCode(err), rest.ResponseError{Message: err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}

func getStatusCode(err error) int {
	if err == nil {
		return http.StatusOK
	}

	switch {
	case errors.Is(err, workout.ErrInvalidWorkoutSession), errors.Is(err, workout.ErrInvalidWorkoutItem), errors.Is(err, workout.ErrInvalidSet):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
