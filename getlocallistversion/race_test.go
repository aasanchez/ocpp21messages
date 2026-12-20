//go:build !functional && !integration

package getlocallistversion_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getlocallistversion"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_GetLocalListVersion builds each part of GetLocalListVersion from its
// sample, then changes the fields that the caller passed in (one goroutine)
// while the other goroutines compare the message with a second one built from
// the same sample. A message that shared memory with its fields would fail.
func TestRace_GetLocalListVersion(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.GetLocalListVersionRequest,
			testutil.NoError(getlocallistversion.NewRequest),
		),
		"Response": testutil.RaceOf(
			sample.GetLocalListVersionResponse,
			testutil.NoError(getlocallistversion.NewResponse),
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
