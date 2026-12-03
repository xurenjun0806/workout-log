package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/xurenjun0806/workout-log/backend/infrastructure/repositories/db/adapter/mysql"
	restExercise "github.com/xurenjun0806/workout-log/backend/interfaces/rest/exercise"
	"github.com/xurenjun0806/workout-log/backend/interfaces/rest/middleware"
	usecaseExercise "github.com/xurenjun0806/workout-log/backend/usecase/exercise"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{AddSource: true}))
	if err := run(logger); err != nil {
		logger.Error("application terminated with error", slog.Any("err", err))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	err := godotenv.Load()
	if err != nil {
		logger.Warn("Error loading .env file", slog.Any("err", err))
	}

	env, err := loadEnvConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	connection := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", env.dbUser, env.dbPass, env.dbHost, env.dbPort, env.dbName)
	val := url.Values{}
	val.Add("parseTime", "1")
	dsn := fmt.Sprintf("%s?%s", connection, val.Encode())
	dbConn, err := sql.Open(`mysql`, dsn)
	if err != nil {
		return fmt.Errorf("failed to open connection to database: %w", err)
	}

	defer func() {
		err := dbConn.Close()
		if err != nil {
			logger.Error("got error when closing the DB connection", slog.Any("err", err))
		}
	}()

	err = dbConn.Ping()
	if err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	e := echo.New()
	timeoutContext := time.Duration(env.contextTimeout) * time.Second
	e.Use(middleware.SetRequestContextWithTimeout(timeoutContext))

	exerciseRepo := mysql.NewExerciseRepository(logger.With("component", "exercise_repository"), dbConn)
	restExercise.NewExerciseHandler(e, logger.With("component", "exercise_handler"), usecaseExercise.NewUseCase(exerciseRepo))

	// Start Server
	return e.Start(env.serverAddress)
}
