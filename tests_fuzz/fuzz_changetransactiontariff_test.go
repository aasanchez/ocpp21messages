//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/changetransactiontariff"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	types "github.com/evcorehq/ocpp21types"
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
