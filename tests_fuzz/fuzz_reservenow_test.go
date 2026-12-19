//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/reservenow"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzReserveNowRequest fuzzes the rules of id and evseId in
// reservenow.NewRequest.
func FuzzReserveNowRequest(f *testing.F) {
	const (
		idValueMin      = 0
		idValueBelowMin = -1
		evseIdMin       = 0
		evseIdBelowMin  = -1
	)

	f.Add(idValueMin, evseIdMin)
	f.Add(idValueBelowMin, evseIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			idValue int,
			evseId int,
		) {
			fields := sample.ReserveNowRequest()

			var failing []string

			idValueItem := integerOrSkip(t, idValue)
			idValueBad := idValue < idValueMin
			fields.Id = idValueItem
			failing = failIf(failing, "id", idValueBad)
			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = &evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := reservenow.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzReserveNowResponse fuzzes the rules of status in reservenow.NewResponse.
func FuzzReserveNowResponse(f *testing.F) {
	f.Add(string(types.ReserveNowStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ReserveNowResponse()

			var failing []string

			statusItem := types.ReserveNowStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := reservenow.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
