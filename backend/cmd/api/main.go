package main

import (
	"database/sql"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/xurenjun0806/workout-log/backend/infrastructure/repositories/db/adapter/mysql"
	restExercise "github.com/xurenjun0806/workout-log/backend/interfaces/rest/exercise"
	"github.com/xurenjun0806/workout-log/backend/interfaces/rest/middleware"
	usecaseExercise "github.com/xurenjun0806/workout-log/backend/usecase/exercise"
)

const (
	defaultTimeout = 30
	defaultAddress = ":9090"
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

	dbHost := os.Getenv("DATABASE_HOST")
	dbPort := os.Getenv("DATABASE_PORT")
	dbUser := os.Getenv("DATABASE_USER")
	dbPass := os.Getenv("DATABASE_PASS")
	dbName := os.Getenv("DATABASE_NAME")
	connection := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbUser, dbPass, dbHost, dbPort, dbName)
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
	timeoutStr := os.Getenv("CONTEXT_TIMEOUT")
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil {
		logger.Info("failed to parse timeout, using default timeout")
		timeout = defaultTimeout
	}
	timeoutContext := time.Duration(timeout) * time.Second
	e.Use(middleware.SetRequestContextWithTimeout(timeoutContext))

	exerciseRepo := mysql.NewExerciseRepository(logger.With("component", "exercise_repository"), dbConn)
	restExercise.NewExerciseHandler(e, logger.With("component", "exercise_handler"), usecaseExercise.NewUseCase(exerciseRepo))

	// Start Server
	address := os.Getenv("SERVER_ADDRESS")
	if address == "" {
		address = defaultAddress
	}

	return e.Start(address)
}
