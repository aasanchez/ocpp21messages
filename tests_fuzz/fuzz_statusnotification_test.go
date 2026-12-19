//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/statusnotification"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzStatusNotificationRequest fuzzes the rules of connectorStatus, evseId and
// connectorId in statusnotification.NewRequest.
func FuzzStatusNotificationRequest(f *testing.F) {
	const (
		evseIdMin           = 0
		evseIdBelowMin      = -1
		connectorIdMin      = 0
		connectorIdBelowMin = -1
	)

	f.Add(
		string(types.ConnectorStatusEnumTypeAvailable),
		evseIdMin,
		connectorIdMin,
	)
	f.Add(seedBogus, evseIdBelowMin, connectorIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			connectorStatus string,
			evseId int,
			connectorId int,
		) {
			fields := sample.StatusNotificationRequest()

			var failing []string

			connectorStatusItem := types.ConnectorStatusEnumType(
				connectorStatus,
			)
			connectorStatusBad := !connectorStatusItem.IsValid()
			fields.ConnectorStatus = connectorStatusItem
			failing = failIf(failing, "connectorStatus", connectorStatusBad)
			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)
			connectorIdItem := integerOrSkip(t, connectorId)
			connectorIdBad := connectorId < connectorIdMin
			fields.ConnectorId = connectorIdItem
			failing = failIf(failing, "connectorId", connectorIdBad)

			_, err := statusnotification.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
