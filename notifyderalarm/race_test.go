//go:build !functional && !integration

package notifyderalarm_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyderalarm"
)

// TestRace_NotifyDERAlarm builds each part of NotifyDERAlarm from its sample,
// then changes the fields that the caller passed in (one goroutine) while the
// other goroutines compare the message with a second one built from the same
// sample. A message that shared memory with its fields would fail.
func TestRace_NotifyDERAlarm(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.NotifyDERAlarmRequest,
			notifyderalarm.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.NotifyDERAlarmResponse,
			testutil.NoError(notifyderalarm.NewResponse),
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
