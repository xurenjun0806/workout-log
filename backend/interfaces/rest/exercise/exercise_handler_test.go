package exercise

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xurenjun0806/workout-log/backend/domain/aggregates/exercise"
	"github.com/xurenjun0806/workout-log/backend/interfaces/rest"
)

func TestMakeErrorResponse(t *testing.T) {
	tests := []struct {
		name       string
		targetErr  error
		httpStatus int
		message    string
	}{
		{name: "InvalidExerciseID", targetErr: exercise.ErrInvalidExerciseID, httpStatus: http.StatusBadRequest, message: "invalid exercise ID"},
		{name: "InvalidExerciseName", targetErr: exercise.ErrInvalidExerciseName, httpStatus: http.StatusBadRequest, message: "invalid exercise Name"},
		{name: "ExerciseNotFound", targetErr: exercise.ErrNotFound, httpStatus: http.StatusNotFound, message: "exercise not found"},
		{name: "WrappingInvalidExerciseID", targetErr: fmt.Errorf("wrapping %w", exercise.ErrInvalidExerciseID), httpStatus: http.StatusBadRequest, message: "wrapping invalid exercise ID"},
		{name: "WrappingInvalidExerciseName", targetErr: fmt.Errorf("wrapping %w", exercise.ErrInvalidExerciseName), httpStatus: http.StatusBadRequest, message: "wrapping invalid exercise Name"},
		{name: "WrappingExerciseNotFound", targetErr: fmt.Errorf("wrapping %w", exercise.ErrNotFound), httpStatus: http.StatusNotFound, message: "wrapping exercise not found"},
		{name: "OtherError", targetErr: errors.New("other error"), httpStatus: http.StatusInternalServerError, message: "system error."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			var textBuf bytes.Buffer
			handler := &Handler{
				logger: slog.New(slog.NewTextHandler(&textBuf, nil)),
			}

			req := httptest.NewRequest(http.MethodPost, "/exercises", nil)
			rec := httptest.NewRecorder()
			err := handler.makeErrorResponse(e.NewContext(req, rec), tt.targetErr)
			require.NoError(t, err)
			assert.Equal(t, tt.httpStatus, rec.Code)
			assert.Equal(t, tt.message, getResponseErrorMessage(t, rec.Body.Bytes()))
			if tt.httpStatus == http.StatusInternalServerError {
				assert.Contains(t, textBuf.String(), tt.targetErr.Error())
			}
		})
	}
}

type mockUseCase struct {
	fetchFunc          func(c context.Context, limit *int64) ([]exercise.Exercise, error)
	getByIdFunc        func(c context.Context, id string) (exercise.Exercise, error)
	createExerciseFunc func(c context.Context, name string, bodyPart string, description string) (exercise.Exercise, error)
	deleteFunc         func(c context.Context, id string) error
}

func (m mockUseCase) Fetch(c context.Context, limit *int64) ([]exercise.Exercise, error) {
	if m.fetchFunc == nil {
		return []exercise.Exercise{}, nil
	}

	return m.fetchFunc(c, limit)
}

func (m mockUseCase) GetByID(c context.Context, id string) (exercise.Exercise, error) {
	if m.getByIdFunc == nil {
		return exercise.Exercise{}, nil
	}

	return m.getByIdFunc(c, id)
}

func (m mockUseCase) CreateExercise(c context.Context, name string, bodyPart string, description string) (exercise.Exercise, error) {
	if m.createExerciseFunc == nil {
		return exercise.Exercise{}, nil
	}

	return m.createExerciseFunc(c, name, bodyPart, description)
}

func (m mockUseCase) Delete(c context.Context, id string) error {
	if m.deleteFunc == nil {
		return nil
	}

	return m.deleteFunc(c, id)
}

func getResponseErrorMessage(t *testing.T, body []byte) string {
	t.Helper()
	var got rest.ResponseError
	err := json.Unmarshal(body, &got)
	require.NoError(t, err)
	return got.Message
}
