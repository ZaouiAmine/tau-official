package containers

import (
	"errors"
	"testing"

	"gotest.tools/v3/assert"
)

func TestExit137IsOutOfMemory(t *testing.T) {
	err := errorContainerExitCode("id", "image", 137)
	assert.ErrorIs(t, err, ErrorExitCode)
	assert.ErrorIs(t, err, ErrorOutOfMemory)
	assert.Assert(t, !errors.Is(errorContainerExitCode("id", "image", 1), ErrorOutOfMemory))
}
