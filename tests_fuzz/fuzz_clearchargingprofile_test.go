//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/clearchargingprofile"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzClearChargingProfileResponse fuzzes the rules of status in
// clearchargingprofile.NewResponse.
func FuzzClearChargingProfileResponse(f *testing.F) {
	f.Add(string(types.ClearChargingProfileStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ClearChargingProfileResponse()

			var failing []string

			statusItem := types.ClearChargingProfileStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := clearchargingprofile.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
