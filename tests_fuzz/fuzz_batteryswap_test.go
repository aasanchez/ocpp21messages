//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/batteryswap"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzBatterySwapRequest fuzzes the rules of eventType and batteryData in
// batteryswap.NewRequest.
func FuzzBatterySwapRequest(f *testing.F) {
	const (
		batteryDataMinItems = 1
	)

	f.Add(string(types.BatterySwapEventEnumTypeBatteryIn), uint8(seedOneItem))
	f.Add(seedBogus, uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			eventType string,
			batteryDataCount uint8,
		) {
			fields := sample.BatterySwapRequest()

			var failing []string

			eventTypeItem := types.BatterySwapEventEnumType(eventType)
			eventTypeBad := !eventTypeItem.IsValid()
			fields.EventType = eventTypeItem
			failing = failIf(failing, "eventType", eventTypeBad)
			fields.BatteryData = slices.Repeat(
				[]types.BatteryDataType{fields.BatteryData[firstItem]},
				int(batteryDataCount),
			)
			failing = failIf(
				failing,
				"batteryData",
				int(batteryDataCount) < batteryDataMinItems,
			)

			_, err := batteryswap.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
