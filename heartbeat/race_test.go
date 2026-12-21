//go:build !functional && !integration

package heartbeat_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/heartbeat"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_Heartbeat builds each part of Heartbeat from its sample, then
// changes the fields that the caller passed in (one goroutine) while the other
// goroutines compare the message with a second one built from the same sample.
// A message that shared memory with its fields would fail.
func TestRace_Heartbeat(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.HeartbeatRequest,
			testutil.NoError(heartbeat.NewRequest),
		),
		"Response": testutil.RaceOf(
			sample.HeartbeatResponse,
			testutil.NoError(heartbeat.NewResponse),
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
