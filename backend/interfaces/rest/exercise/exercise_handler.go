package exercise

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/xurenjun0806/workout-log/backend/domain/aggregates/exercise"
	"github.com/xurenjun0806/workout-log/backend/interfaces/rest"
)

type UseCase interface {
	Fetch(c context.Context, limit *int64) ([]exercise.Exercise, error)
	GetByID(c context.Context, id string) (exercise.Exercise, error)
	//Search(ctx context.Context, parm SearchParam)
	CreateExercise(c context.Context, name string, bodyPart string, description string) (exercise.Exercise, error)
	Delete(c context.Context, id string) error
}

type Handler struct {
	logger  *slog.Logger
	useCase UseCase
}

func NewExerciseHandler(e *echo.Echo, logger *slog.Logger, useCase UseCase) {
	handler := &Handler{
		logger:  logger,
		useCase: useCase,
	}
	e.POST("/exercises", handler.Create)
	e.GET("/exercises", handler.Fetch)
	e.GET("/exercises/:id", handler.GetByID)
	//e.GET("/exercises/search", handler.Search)
	e.DELETE("/exercises", handler.Delete)
}

func (e *Handler) Create(c echo.Context) error {
	input := new(CreateExerciseRequest)
	if err := c.Bind(input); err != nil {
		return err
	}
	if ok, err := rest.IsRequestValid(input); !ok {
		return c.JSON(http.StatusBadRequest, rest.ResponseError{Message: err.Error()})
	}

	ctx := c.Request().Context()
	createExercise, err := e.useCase.CreateExercise(ctx, input.Name, input.BodyPart, input.Description)
	if err != nil {
		return e.makeErrorResponse(c, err)
	}

	return c.JSON(http.StatusCreated, toExerciseResponse(createExercise))
}

func (e *Handler) Fetch(c echo.Context) error {
	input := new(FetchExercisesRequest)
	if err := c.Bind(input); err != nil {
		return c.JSON(http.StatusBadRequest, rest.ResponseError{Message: exercise.ErrLimit.Error()})
	}
	if ok, _ := rest.IsRequestValid(input); !ok {
		return c.JSON(http.StatusBadRequest, rest.ResponseError{Message: exercise.ErrLimit.Error()})
	}

	ctx := c.Request().Context()
	exercises, err := e.useCase.Fetch(ctx, input.Limit)
	if err != nil {
		return e.makeErrorResponse(c, err)
	}

	response := rest.Map(exercises, func(e exercise.Exercise) Response { return toExerciseResponse(e) })
	return c.JSON(http.StatusOK, response)
}

func (e *Handler) GetByID(c echo.Context) error {
	id := c.Param("id")
	ctx := c.Request().Context()
	getByID, err := e.useCase.GetByID(ctx, id)
	if err != nil {
		return e.makeErrorResponse(c, err)
	}

	return c.JSON(http.StatusOK, toExerciseResponse(getByID))
}

type deleteRequest struct {
	ID string `json:"id" validate:"required"`
}

func (e *Handler) Delete(c echo.Context) error {
	input := new(deleteRequest)
	if err := c.Bind(input); err != nil {
		return err
	}

	ctx := c.Request().Context()
	err := e.useCase.Delete(ctx, input.ID)
	if err != nil {
		return e.makeErrorResponse(c, err)
	}

	return c.NoContent(http.StatusNoContent)
}

func (e *Handler) makeErrorResponse(c echo.Context, err error) error {
	switch {
	case errors.Is(err, exercise.ErrInvalidExerciseID), errors.Is(err, exercise.ErrInvalidExerciseName):
		return c.JSON(http.StatusBadRequest, rest.ResponseError{Message: err.Error()})
	case errors.Is(err, exercise.ErrNotFound):
		return c.JSON(http.StatusNotFound, rest.ResponseError{Message: err.Error()})
	default:
		e.logger.Error("system error.", slog.Any("err", err))
		return c.JSON(http.StatusInternalServerError, rest.ResponseError{Message: "system error."})
	}
}
