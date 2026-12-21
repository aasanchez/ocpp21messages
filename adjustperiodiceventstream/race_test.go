//go:build !functional && !integration

package adjustperiodiceventstream_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/adjustperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_AdjustPeriodicEventStream builds each part of
// AdjustPeriodicEventStream from its sample, then changes the fields that the
// caller passed in (one goroutine) while the other goroutines compare the
// message with a second one built from the same sample. A message that shared
// memory with its fields would fail.
func TestRace_AdjustPeriodicEventStream(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.AdjustPeriodicEventStreamRequest,
			adjustperiodiceventstream.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.AdjustPeriodicEventStreamResponse,
			adjustperiodiceventstream.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
