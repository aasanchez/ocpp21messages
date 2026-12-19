//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifysettlement"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzNotifySettlementRequest fuzzes the rules of status in
// notifysettlement.NewRequest.
func FuzzNotifySettlementRequest(f *testing.F) {
	f.Add(string(types.PaymentStatusEnumTypeSettled))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.NotifySettlementRequest()

			var failing []string

			statusItem := types.PaymentStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := notifysettlement.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
