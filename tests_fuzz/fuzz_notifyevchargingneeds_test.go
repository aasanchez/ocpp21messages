//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifyevchargingneeds"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzNotifyEVChargingNeedsRequest fuzzes the rules of evseId and
// maxScheduleTuples in notifyevchargingneeds.NewRequest.
func FuzzNotifyEVChargingNeedsRequest(f *testing.F) {
	const (
		evseIdMin              = 1
		evseIdBelowMin         = 0
		scheduleTuplesMin      = 0
		scheduleTuplesBelowMin = -1
	)

	f.Add(evseIdMin, scheduleTuplesMin)
	f.Add(evseIdBelowMin, scheduleTuplesBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
			scheduleTuples int,
		) {
			fields := sample.NotifyEVChargingNeedsRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)
			scheduleTuplesItem := integerOrSkip(t, scheduleTuples)
			scheduleTuplesBad := scheduleTuples < scheduleTuplesMin
			fields.MaxScheduleTuples = &scheduleTuplesItem
			failing = failIf(failing, "maxScheduleTuples", scheduleTuplesBad)

			_, err := notifyevchargingneeds.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzNotifyEVChargingNeedsResponse fuzzes the rules of status in
// notifyevchargingneeds.NewResponse.
func FuzzNotifyEVChargingNeedsResponse(f *testing.F) {
	f.Add(string(types.NotifyEVChargingNeedsStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.NotifyEVChargingNeedsResponse()

			var failing []string

			statusItem := types.NotifyEVChargingNeedsStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := notifyevchargingneeds.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
