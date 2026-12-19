//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/pulldynamicscheduleupdate"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzPullDynamicScheduleUpdateResponse fuzzes the rules of status in
// pulldynamicscheduleupdate.NewResponse.
func FuzzPullDynamicScheduleUpdateResponse(f *testing.F) {
	f.Add(string(types.ChargingProfileStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.PullDynamicScheduleUpdateResponse()

			var failing []string

			statusItem := types.ChargingProfileStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := pulldynamicscheduleupdate.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
