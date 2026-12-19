//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/unlockconnector"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzUnlockConnectorRequest fuzzes the rules of evseId and connectorId in
// unlockconnector.NewRequest.
func FuzzUnlockConnectorRequest(f *testing.F) {
	const (
		evseIdMin           = 0
		evseIdBelowMin      = -1
		connectorIdMin      = 0
		connectorIdBelowMin = -1
	)

	f.Add(evseIdMin, connectorIdMin)
	f.Add(evseIdBelowMin, connectorIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
			connectorId int,
		) {
			fields := sample.UnlockConnectorRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)
			connectorIdItem := integerOrSkip(t, connectorId)
			connectorIdBad := connectorId < connectorIdMin
			fields.ConnectorId = connectorIdItem
			failing = failIf(failing, "connectorId", connectorIdBad)

			_, err := unlockconnector.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzUnlockConnectorResponse fuzzes the rules of status in
// unlockconnector.NewResponse.
func FuzzUnlockConnectorResponse(f *testing.F) {
	f.Add(string(types.UnlockStatusEnumTypeUnlocked))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.UnlockConnectorResponse()

			var failing []string

			statusItem := types.UnlockStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := unlockconnector.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
