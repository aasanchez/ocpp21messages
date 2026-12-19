//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/setchargingprofile"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzSetChargingProfileRequest fuzzes the rules of evseId in
// setchargingprofile.NewRequest.
func FuzzSetChargingProfileRequest(f *testing.F) {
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
			fields := sample.SetChargingProfileRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := setchargingprofile.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzSetChargingProfileResponse fuzzes the rules of status in
// setchargingprofile.NewResponse.
func FuzzSetChargingProfileResponse(f *testing.F) {
	f.Add(string(types.ChargingProfileStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.SetChargingProfileResponse()

			var failing []string

			statusItem := types.ChargingProfileStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := setchargingprofile.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
