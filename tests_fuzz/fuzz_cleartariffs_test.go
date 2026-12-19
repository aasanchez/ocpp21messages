//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/cleartariffs"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzClearTariffsRequest fuzzes the rules of evseId in
// cleartariffs.NewRequest.
func FuzzClearTariffsRequest(f *testing.F) {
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
			fields := sample.ClearTariffsRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = &evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := cleartariffs.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzClearTariffsResponse fuzzes the rules of clearTariffsResult in
// cleartariffs.NewResponse.
func FuzzClearTariffsResponse(f *testing.F) {
	const (
		tariffsResultMinItems = 1
	)

	f.Add(uint8(seedOneItem))
	f.Add(uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			tariffsResultCount uint8,
		) {
			fields := sample.ClearTariffsResponse()

			var failing []string

			fields.ClearTariffsResult = slices.Repeat(
				[]types.ClearTariffsResultType{
					fields.ClearTariffsResult[firstItem],
				},
				int(tariffsResultCount),
			)
			failing = failIf(
				failing,
				"clearTariffsResult",
				int(tariffsResultCount) < tariffsResultMinItems,
			)

			_, err := cleartariffs.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
