//go:build !functional && !integration

package clone_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/clone"
)

// value is the value that the tests copy.
const value = "value"

func TestPointer(t *testing.T) {
	t.Parallel()

	if got := clone.Pointer[string](nil); got != nil {
		t.Errorf("Pointer(nil) = %v, want nil", got)
	}

	original := value
	copied := clone.Pointer(&original)

	if copied == &original || *copied != value {
		t.Errorf("Pointer(&original) = %p, want a new pointer to %q",
			copied, value)
	}
}

func TestSlice(t *testing.T) {
	t.Parallel()

	if got := clone.Slice[[]string](nil); got != nil {
		t.Errorf("Slice(nil) = %v, want nil", got)
	}

	if got := clone.Slice([]string{}); got == nil || len(got) != len("") {
		t.Errorf("Slice([]string{}) = %#v, want an empty slice", got)
	}

	values := []string{value}
	copied := clone.Slice(values)
	clear(values)

	if !slices.Equal(copied, []string{value}) {
		t.Errorf("Slice(values) = %v, want [%s] after a change of values",
			copied, value)
	}
}
