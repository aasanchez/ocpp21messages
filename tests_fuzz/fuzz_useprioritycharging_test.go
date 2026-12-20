//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/useprioritycharging"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzUsePriorityChargingResponse fuzzes the rules of status in
// useprioritycharging.NewResponse.
func FuzzUsePriorityChargingResponse(f *testing.F) {
	f.Add(string(types.PriorityChargingStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.UsePriorityChargingResponse()

			var failing []string

			statusItem := types.PriorityChargingStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := useprioritycharging.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
