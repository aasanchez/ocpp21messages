//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/requeststoptransaction"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzRequestStopTransactionResponse fuzzes the rules of status in
// requeststoptransaction.NewResponse.
func FuzzRequestStopTransactionResponse(f *testing.F) {
	f.Add(string(types.RequestStartStopStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.RequestStopTransactionResponse()

			var failing []string

			statusItem := types.RequestStartStopStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := requeststoptransaction.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
