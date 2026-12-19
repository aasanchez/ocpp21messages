//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/getcompositeschedule"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzGetCompositeScheduleRequest fuzzes the rules of chargingRateUnit and
// evseId in getcompositeschedule.NewRequest.
func FuzzGetCompositeScheduleRequest(f *testing.F) {
	const (
		evseIdMin      = 0
		evseIdBelowMin = -1
	)

	f.Add(string(types.ChargingRateUnitEnumTypeW), evseIdMin)
	f.Add(seedBogus, evseIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			rateUnit string,
			evseId int,
		) {
			fields := sample.GetCompositeScheduleRequest()

			var failing []string

			rateUnitItem := types.ChargingRateUnitEnumType(rateUnit)
			rateUnitBad := !rateUnitItem.IsValid()
			fields.ChargingRateUnit = &rateUnitItem
			failing = failIf(failing, "chargingRateUnit", rateUnitBad)
			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := getcompositeschedule.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetCompositeScheduleResponse fuzzes the rules of status in
// getcompositeschedule.NewResponse.
func FuzzGetCompositeScheduleResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetCompositeScheduleResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getcompositeschedule.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
