//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/updatedynamicschedule"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzUpdateDynamicScheduleResponse fuzzes the rules of status in
// updatedynamicschedule.NewResponse.
func FuzzUpdateDynamicScheduleResponse(f *testing.F) {
	f.Add(string(types.ChargingProfileStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.UpdateDynamicScheduleResponse()

			var failing []string

			statusItem := types.ChargingProfileStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := updatedynamicschedule.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
