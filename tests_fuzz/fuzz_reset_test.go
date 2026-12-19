//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/reset"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzResetRequest fuzzes the rules of type and evseId in reset.NewRequest.
func FuzzResetRequest(f *testing.F) {
	const (
		evseIdMin      = 0
		evseIdBelowMin = -1
	)

	f.Add(string(types.ResetEnumTypeImmediate), evseIdMin)
	f.Add(seedBogus, evseIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			typ string,
			evseId int,
		) {
			fields := sample.ResetRequest()

			var failing []string

			typItem := types.ResetEnumType(typ)
			typBad := !typItem.IsValid()
			fields.Type = typItem
			failing = failIf(failing, "type", typBad)
			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = &evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := reset.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzResetResponse fuzzes the rules of status in reset.NewResponse.
func FuzzResetResponse(f *testing.F) {
	f.Add(string(types.ResetStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ResetResponse()

			var failing []string

			statusItem := types.ResetStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := reset.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
