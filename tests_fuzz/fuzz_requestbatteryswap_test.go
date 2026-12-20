//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/requestbatteryswap"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzRequestBatterySwapResponse fuzzes the rules of status in
// requestbatteryswap.NewResponse.
func FuzzRequestBatterySwapResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.RequestBatterySwapResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := requestbatteryswap.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
