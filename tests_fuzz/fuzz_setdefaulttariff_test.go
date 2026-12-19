//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/setdefaulttariff"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzSetDefaultTariffRequest fuzzes the rules of evseId in
// setdefaulttariff.NewRequest.
func FuzzSetDefaultTariffRequest(f *testing.F) {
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
			fields := sample.SetDefaultTariffRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := setdefaulttariff.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzSetDefaultTariffResponse fuzzes the rules of status in
// setdefaulttariff.NewResponse.
func FuzzSetDefaultTariffResponse(f *testing.F) {
	f.Add(string(types.TariffSetStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.SetDefaultTariffResponse()

			var failing []string

			statusItem := types.TariffSetStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := setdefaulttariff.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
