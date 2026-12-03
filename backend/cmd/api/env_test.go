package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBetween(t *testing.T) {
	rule := between(1, 10)

	assert.Error(t, rule(0))
	assert.NoError(t, rule(1))
	assert.NoError(t, rule(5))
	assert.NoError(t, rule(10))
	assert.Error(t, rule(11))
}

func TestAtLeast(t *testing.T) {
	rule := atLeast(5)

	assert.Error(t, rule(0))
	assert.Error(t, rule(4))
	assert.NoError(t, rule(5))
	assert.NoError(t, rule(6))
}

func TestEnvReaderParseInt_Valid(t *testing.T) {
	var er envReader

	intVal, err := er.parseInt("1", []intRule{})
	assert.Equal(t, 1, intVal)
	assert.NoError(t, err)
}

func TestEnvReaderParseInt_InvalidRaw(t *testing.T) {
	var er envReader

	intVal, err := er.parseInt("abc", []intRule{})
	assert.Equal(t, 0, intVal)
	assert.Error(t, err)
}

func TestEnvReaderParseInt_RawEmpty(t *testing.T) {
	var er envReader

	intVal, err := er.parseInt("", []intRule{})
	assert.Equal(t, 0, intVal)
	assert.Error(t, err)
}

func TestEnvReaderParseInt_RuleViolation(t *testing.T) {
	var er envReader

	intVal, err := er.parseInt("1", []intRule{atLeast(5)})
	assert.Equal(t, 0, intVal)
	assert.Error(t, err)
}
