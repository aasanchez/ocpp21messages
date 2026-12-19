//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/afrrsignal"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzAFRRSignalResponse fuzzes the rules of status in afrrsignal.NewResponse.
func FuzzAFRRSignalResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.AFRRSignalResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := afrrsignal.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
