package main

import "errors"

const (
	defaultTimeout = 30
	defaultAddress = ":9090"
)

type config struct {
	dbHost         string
	dbPort         int
	dbUser         string
	dbPass         string
	dbName         string
	serverAddress  string
	contextTimeout int
}

func loadEnvConfig() (config, error) {
	var cfg config
	var er envReader
	cfg.dbHost = er.requiredStrEnv("DATABASE_HOST")
	cfg.dbPort = er.requiredIntEnv("DATABASE_PORT", between(1, 65535))
	cfg.dbUser = er.requiredStrEnv("DATABASE_USER")
	cfg.dbPass = er.requiredStrEnv("DATABASE_PASS")
	cfg.dbName = er.requiredStrEnv("DATABASE_NAME")
	cfg.serverAddress = er.optionalStrEnv("SERVER_ADDRESS", defaultAddress)
	cfg.contextTimeout = er.optionalIntEnv("CONTEXT_TIMEOUT", defaultTimeout, atLeast(1))
	if len(er.errors) != 0 {
		return config{}, errors.Join(er.errors...)
	}

	return cfg, nil
}
