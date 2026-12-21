//go:build !functional && !integration

package gettariffs_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/gettariffs"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_GetTariffs builds each part of GetTariffs from its sample, then
// changes the fields that the caller passed in (one goroutine) while the other
// goroutines compare the message with a second one built from the same sample.
// A message that shared memory with its fields would fail.
func TestRace_GetTariffs(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.GetTariffsRequest,
			gettariffs.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.GetTariffsResponse,
			gettariffs.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
