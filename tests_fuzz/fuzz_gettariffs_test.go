//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/gettariffs"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzGetTariffsRequest fuzzes the rules of evseId in gettariffs.NewRequest.
func FuzzGetTariffsRequest(f *testing.F) {
	const (
		evseIdMin      = 0
		evseIdBelowMin = -1
	)

	f.Add(evseIdMin)
	f.Add(evseIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
		) {
			fields := sample.GetTariffsRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := gettariffs.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetTariffsResponse fuzzes the rules of status in gettariffs.NewResponse.
func FuzzGetTariffsResponse(f *testing.F) {
	f.Add(string(types.TariffGetStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetTariffsResponse()

			var failing []string

			statusItem := types.TariffGetStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := gettariffs.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
