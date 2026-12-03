package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

type envReader struct {
	errors []error
}

func (r *envReader) requiredStrEnv(key string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}

	r.errors = append(r.errors, fmt.Errorf("%s is required", key))
	return ""
}

func (r *envReader) requiredIntEnv(key string, rules ...intRule) int {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		r.errors = append(r.errors, fmt.Errorf("%s is required", key))
		return 0
	}

	intVal, err := r.parseInt(val, rules)
	if err != nil {
		r.errors = append(r.errors, fmt.Errorf("invalid %s: %w", key, err))
		return 0
	}

	return intVal
}

func (r *envReader) optionalStrEnv(key string, defaultVal string) string {
	val, ok := os.LookupEnv(key)
	if !ok {
		return defaultVal
	}

	if val == "" {
		r.errors = append(r.errors, fmt.Errorf("invalid value %s empty", key))
	}

	return val
}

func (r *envReader) optionalIntEnv(key string, defaultVal int, rules ...intRule) int {
	val, ok := os.LookupEnv(key)
	if !ok {
		return defaultVal
	}

	intVal, err := r.parseInt(val, rules)
	if err != nil {
		r.errors = append(r.errors, fmt.Errorf("invalid %s: %w", key, err))
		return 0
	}

	return intVal
}

func (r *envReader) parseInt(raw string, rules []intRule) (int, error) {
	intVal, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}

	for _, rule := range rules {
		if err := rule(intVal); err != nil {
			return 0, err
		}
	}

	return intVal, nil
}

type intRule func(v int) error

func between(min, max int) intRule {
	return func(v int) error {
		if v < min || v > max {
			return fmt.Errorf("must be between %d and %d (got %d)", min, max, v)
		}
		return nil
	}
}

func atLeast(min int) intRule {
	return between(min, math.MaxInt)
}
