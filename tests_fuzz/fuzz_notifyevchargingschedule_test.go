//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifyevchargingschedule"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzNotifyEVChargingScheduleRequest fuzzes the rules of evseId and
// selectedChargingScheduleId in notifyevchargingschedule.NewRequest.
func FuzzNotifyEVChargingScheduleRequest(f *testing.F) {
	const (
		evseIdMin          = 1
		evseIdBelowMin     = 0
		scheduleIdMin      = 0
		scheduleIdBelowMin = -1
	)

	f.Add(evseIdMin, scheduleIdMin)
	f.Add(evseIdBelowMin, scheduleIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
			scheduleId int,
		) {
			fields := sample.NotifyEVChargingScheduleRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)
			scheduleIdItem := integerOrSkip(t, scheduleId)
			scheduleIdBad := scheduleId < scheduleIdMin
			fields.SelectedChargingScheduleId = &scheduleIdItem
			failing = failIf(
				failing,
				"selectedChargingScheduleId",
				scheduleIdBad,
			)

			_, err := notifyevchargingschedule.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzNotifyEVChargingScheduleResponse fuzzes the rules of status in
// notifyevchargingschedule.NewResponse.
func FuzzNotifyEVChargingScheduleResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.NotifyEVChargingScheduleResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := notifyevchargingschedule.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
