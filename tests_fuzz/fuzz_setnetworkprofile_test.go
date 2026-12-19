//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/setnetworkprofile"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzSetNetworkProfileResponse fuzzes the rules of status in
// setnetworkprofile.NewResponse.
func FuzzSetNetworkProfileResponse(f *testing.F) {
	f.Add(string(types.SetNetworkProfileStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.SetNetworkProfileResponse()

			var failing []string

			statusItem := types.SetNetworkProfileStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := setnetworkprofile.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
