//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/clearchargingprofile"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	types "github.com/evcorehq/ocpp21types"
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
