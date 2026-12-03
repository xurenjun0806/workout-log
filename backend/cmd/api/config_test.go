package main

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadEnvConfig_Valid(t *testing.T) {
	setTestEnv(t)

	cfg, err := loadEnvConfig()
	require.NoError(t, err)
	assert.Equal(t, "localhost", cfg.dbHost)
	assert.Equal(t, 1234, cfg.dbPort)
	assert.Equal(t, "ut_user", cfg.dbUser)
	assert.Equal(t, "ut_pass", cfg.dbPass)
	assert.Equal(t, "ut_db", cfg.dbName)
	assert.Equal(t, 500, cfg.contextTimeout)
	assert.Equal(t, ":9999", cfg.serverAddress)
}

func TestLoadEnvConfig_DefaultEnv(t *testing.T) {
	setTestEnv(t)
	unsetEnv(t, "CONTEXT_TIMEOUT")
	unsetEnv(t, "SERVER_ADDRESS")

	cfg, err := loadEnvConfig()
	require.NoError(t, err)
	assert.Equal(t, defaultTimeout, cfg.contextTimeout)
	assert.Equal(t, defaultAddress, cfg.serverAddress)
}

func TestLoadEnvConfig_MissingRequiredEnv(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		empty bool
	}{
		{name: "string型の必須Envがない", key: "DATABASE_HOST", empty: false},
		{name: "int型の必須Envがない", key: "DATABASE_PORT", empty: false},
		{name: "string型の必須Envが空", key: "DATABASE_HOST", empty: true},
		{name: "int型の必須Envが空", key: "DATABASE_PORT", empty: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setTestEnv(t)
			if tt.empty {
				t.Setenv(tt.key, "")
			} else {
				unsetEnv(t, tt.key)
			}

			cfg, err := loadEnvConfig()
			require.Error(t, err)
			assert.Equal(t, fmt.Sprintf("%s is required", tt.key), err.Error())
			assertEmptyEnv(t, cfg)
		})
	}
}

func TestLoadEnvConfig_HasInvalidEnv(t *testing.T) {
	setTestEnv(t)
	t.Setenv("DATABASE_PORT", "abc")

	cfg, err := loadEnvConfig()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid DATABASE_PORT")
	assertEmptyEnv(t, cfg)
}

func TestLoadEnvConfig_DatabasePort(t *testing.T) {
	tests := []struct {
		name    string
		val     string
		intVal  int
		wantErr bool
	}{
		{name: "境界値:0", val: "0", intVal: 0, wantErr: true},
		{name: "境界値:1", val: "1", intVal: 1, wantErr: false},
		{name: "境界値:65535", val: "65535", intVal: 65535, wantErr: false},
		{name: "境界値:65536", val: "65536", intVal: 65536, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setTestEnv(t)
			t.Setenv("DATABASE_PORT", tt.val)

			cfg, err := loadEnvConfig()
			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "invalid DATABASE_PORT")
				assertEmptyEnv(t, cfg)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.intVal, cfg.dbPort)
			}

		})
	}
}

func TestLoadEnvConfig_InvalidTimeout(t *testing.T) {
	tests := []struct {
		name string
		val  string
	}{
		{name: "ゼロ", val: "0"},
		{name: "マイナス値", val: "-1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setTestEnv(t)
			t.Setenv("CONTEXT_TIMEOUT", tt.val)

			cfg, err := loadEnvConfig()
			require.Error(t, err)
			assertErrorCount(t, err, 1)
			assert.Contains(t, err.Error(), "invalid CONTEXT_TIMEOUT")
			assertEmptyEnv(t, cfg)
		})
	}
}

func TestLoadEnvConfig_HasMultipleErrors(t *testing.T) {
	setTestEnv(t)
	t.Setenv("DATABASE_PORT", "999999")
	t.Setenv("DATABASE_NAME", "")
	t.Setenv("CONTEXT_TIMEOUT", "abc")
	t.Setenv("SERVER_ADDRESS", "")

	cfg, err := loadEnvConfig()
	require.Error(t, err)
	assertErrorCount(t, err, 4)
	assert.Contains(t, err.Error(), "DATABASE_NAME is required")
	assert.Contains(t, err.Error(), "invalid CONTEXT_TIMEOUT")
	assert.Contains(t, err.Error(), "invalid DATABASE_PORT")
	assert.Contains(t, err.Error(), "must be between 1 and 65535")
	assert.Contains(t, err.Error(), "invalid value SERVER_ADDRESS empty")
	assertEmptyEnv(t, cfg)
}

func setTestEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_HOST", "localhost")
	t.Setenv("DATABASE_PORT", "1234")
	t.Setenv("DATABASE_USER", "ut_user")
	t.Setenv("DATABASE_PASS", "ut_pass")
	t.Setenv("DATABASE_NAME", "ut_db")
	t.Setenv("CONTEXT_TIMEOUT", "500")
	t.Setenv("SERVER_ADDRESS", ":9999")
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	err := os.Unsetenv(key)
	require.NoError(t, err)
}

func assertEmptyEnv(t *testing.T, cfg config) {
	t.Helper()
	assert.Equal(t, "", cfg.dbHost)
	assert.Equal(t, 0, cfg.dbPort)
	assert.Equal(t, "", cfg.dbUser)
	assert.Equal(t, "", cfg.dbPass)
	assert.Equal(t, "", cfg.dbName)
	assert.Equal(t, 0, cfg.contextTimeout)
	assert.Equal(t, "", cfg.serverAddress)
}

func assertErrorCount(t *testing.T, err error, expectedCount int) {
	t.Helper()
	require.Error(t, err)

	errorCount := 1
	if m, ok := err.(interface{ Unwrap() []error }); ok {
		errorCount = len(m.Unwrap())
	}

	assert.Equal(t, expectedCount, errorCount)
}
