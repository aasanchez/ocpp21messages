//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/metervalues"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzMeterValuesRequest fuzzes the rules of evseId and meterValue in
// metervalues.NewRequest.
func FuzzMeterValuesRequest(f *testing.F) {
	const (
		evseIdMin          = 0
		evseIdBelowMin     = -1
		meterValueMinItems = 1
	)

	f.Add(evseIdMin, uint8(seedOneItem))
	f.Add(evseIdBelowMin, uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
			meterValueCount uint8,
		) {
			fields := sample.MeterValuesRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)
			fields.MeterValue = slices.Repeat(
				[]types.MeterValueType{fields.MeterValue[firstItem]},
				int(meterValueCount),
			)
			failing = failIf(
				failing,
				"meterValue",
				int(meterValueCount) < meterValueMinItems,
			)

			_, err := metervalues.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
