//go:build !functional && !integration

package reservenow_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/reservenow"
)

// TestRace_ReserveNow builds each part of ReserveNow from its sample, then
// changes the fields that the caller passed in (one goroutine) while the other
// goroutines compare the message with a second one built from the same sample.
// A message that shared memory with its fields would fail.
func TestRace_ReserveNow(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.ReserveNowRequest,
			reservenow.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.ReserveNowResponse,
			reservenow.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
