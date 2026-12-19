//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/getchargingprofiles"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzGetChargingProfilesRequest fuzzes the rules of evseId in
// getchargingprofiles.NewRequest.
func FuzzGetChargingProfilesRequest(f *testing.F) {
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
			fields := sample.GetChargingProfilesRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = &evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := getchargingprofiles.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetChargingProfilesResponse fuzzes the rules of status in
// getchargingprofiles.NewResponse.
func FuzzGetChargingProfilesResponse(f *testing.F) {
	f.Add(string(types.GetChargingProfileStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetChargingProfilesResponse()

			var failing []string

			statusItem := types.GetChargingProfileStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getchargingprofiles.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
