//go:build !functional && !integration

package getperiodiceventstream_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_GetPeriodicEventStream builds each part of GetPeriodicEventStream
// from its sample, then changes the fields that the caller passed in (one
// goroutine) while the other goroutines compare the message with a second one
// built from the same sample. A message that shared memory with its fields
// would fail.
func TestRace_GetPeriodicEventStream(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.GetPeriodicEventStreamRequest,
			testutil.NoError(getperiodiceventstream.NewRequest),
		),
		"Response": testutil.RaceOf(
			sample.GetPeriodicEventStreamResponse,
			testutil.NoError(getperiodiceventstream.NewResponse),
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
