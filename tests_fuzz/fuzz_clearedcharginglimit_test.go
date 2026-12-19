//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/clearedcharginglimit"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
)

// FuzzClearedChargingLimitRequest fuzzes the rules of evseId in
// clearedcharginglimit.NewRequest.
func FuzzClearedChargingLimitRequest(f *testing.F) {
	const (
		evseIdMin      = 0
		evseIdBelowMin = -1
	)

	f.Add(evseIdMin)
	f.Add(evseIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
		) {
			fields := sample.ClearedChargingLimitRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = &evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := clearedcharginglimit.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
