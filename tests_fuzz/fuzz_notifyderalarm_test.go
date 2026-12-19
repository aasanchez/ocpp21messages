//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifyderalarm"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzNotifyDERAlarmRequest fuzzes the rules of controlType and gridEventFault
// in notifyderalarm.NewRequest.
func FuzzNotifyDERAlarmRequest(f *testing.F) {
	f.Add(
		string(types.DERControlEnumTypeEnterService),
		string(types.GridEventFaultEnumTypeCurrentImbalance),
	)
	f.Add(seedBogus, seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			controlType string,
			eventFault string,
		) {
			fields := sample.NotifyDERAlarmRequest()

			var failing []string

			controlTypeItem := types.DERControlEnumType(controlType)
			controlTypeBad := !controlTypeItem.IsValid()
			fields.ControlType = controlTypeItem
			failing = failIf(failing, "controlType", controlTypeBad)
			eventFaultItem := types.GridEventFaultEnumType(eventFault)
			eventFaultBad := !eventFaultItem.IsValid()
			fields.GridEventFault = &eventFaultItem
			failing = failIf(failing, "gridEventFault", eventFaultBad)

			_, err := notifyderalarm.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
