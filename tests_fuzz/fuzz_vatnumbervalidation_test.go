//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/vatnumbervalidation"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzVatNumberValidationRequest fuzzes the rules of evseId in
// vatnumbervalidation.NewRequest.
func FuzzVatNumberValidationRequest(f *testing.F) {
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
			fields := sample.VatNumberValidationRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = &evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := vatnumbervalidation.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzVatNumberValidationResponse fuzzes the rules of evseId and status in
// vatnumbervalidation.NewResponse.
func FuzzVatNumberValidationResponse(f *testing.F) {
	const (
		evseIdMin      = 0
		evseIdBelowMin = -1
	)

	f.Add(evseIdMin, string(types.GenericStatusEnumTypeAccepted))
	f.Add(evseIdBelowMin, seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
			status string,
		) {
			fields := sample.VatNumberValidationResponse()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = &evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)
			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := vatnumbervalidation.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
