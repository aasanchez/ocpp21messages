//go:build !functional && !integration

package closeperiodiceventstream_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/closeperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_ClosePeriodicEventStream builds each part of
// ClosePeriodicEventStream from its sample, then changes the fields that the
// caller passed in (one goroutine) while the other goroutines compare the
// message with a second one built from the same sample. A message that shared
// memory with its fields would fail.
func TestRace_ClosePeriodicEventStream(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.ClosePeriodicEventStreamRequest,
			closeperiodiceventstream.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.ClosePeriodicEventStreamResponse,
			testutil.NoError(closeperiodiceventstream.NewResponse),
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
