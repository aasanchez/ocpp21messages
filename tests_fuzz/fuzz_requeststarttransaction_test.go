//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/requeststarttransaction"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzRequestStartTransactionRequest fuzzes the rules of evseId in
// requeststarttransaction.NewRequest.
func FuzzRequestStartTransactionRequest(f *testing.F) {
	const (
		evseIdMin      = 1
		evseIdBelowMin = 0
	)

	f.Add(evseIdMin)
	f.Add(evseIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
		) {
			fields := sample.RequestStartTransactionRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = &evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := requeststarttransaction.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzRequestStartTransactionResponse fuzzes the rules of status in
// requeststarttransaction.NewResponse.
func FuzzRequestStartTransactionResponse(f *testing.F) {
	f.Add(string(types.RequestStartStopStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.RequestStartTransactionResponse()

			var failing []string

			statusItem := types.RequestStartStopStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := requeststarttransaction.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
