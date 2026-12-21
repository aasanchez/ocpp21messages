//go:build !functional && !integration

package updatedynamicschedule_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/updatedynamicschedule"
)

// TestRace_UpdateDynamicSchedule builds each part of UpdateDynamicSchedule from
// its sample, then changes the fields that the caller passed in (one goroutine)
// while the other goroutines compare the message with a second one built from
// the same sample. A message that shared memory with its fields would fail.
func TestRace_UpdateDynamicSchedule(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.UpdateDynamicScheduleRequest,
			testutil.NoError(updatedynamicschedule.NewRequest),
		),
		"Response": testutil.RaceOf(
			sample.UpdateDynamicScheduleResponse,
			updatedynamicschedule.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
