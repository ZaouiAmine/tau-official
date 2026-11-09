package monkey

import (
	"errors"
	"fmt"
	"testing"

	"github.com/taubyte/tau/pkg/containers"
)

func TestFailReasonOnlyForOutOfMemory(t *testing.T) {
	if failReason(fmt.Errorf("building failed with: %w", containers.ErrorOutOfMemory)) == "" {
		t.Fatal("an out of memory failure must not be retried")
	}
	if got := failReason(errors.New("compile error")); got != "" {
		t.Fatalf("an ordinary failure may be retried, got reason %q", got)
	}
}
