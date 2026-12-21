//go:build !functional && !integration

package pulldynamicscheduleupdate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate"
)

// TestRace_PullDynamicScheduleUpdate builds each part of
// PullDynamicScheduleUpdate from its sample, then changes the fields that the
// caller passed in (one goroutine) while the other goroutines compare the
// message with a second one built from the same sample. A message that shared
// memory with its fields would fail.
func TestRace_PullDynamicScheduleUpdate(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.PullDynamicScheduleUpdateRequest,
			testutil.NoError(pulldynamicscheduleupdate.NewRequest),
		),
		"Response": testutil.RaceOf(
			sample.PullDynamicScheduleUpdateResponse,
			pulldynamicscheduleupdate.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
