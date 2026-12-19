//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/changetransactiontariff"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzChangeTransactionTariffResponse fuzzes the rules of status in
// changetransactiontariff.NewResponse.
func FuzzChangeTransactionTariffResponse(f *testing.F) {
	f.Add(string(types.TariffChangeStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ChangeTransactionTariffResponse()

			var failing []string

			statusItem := types.TariffChangeStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := changetransactiontariff.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
