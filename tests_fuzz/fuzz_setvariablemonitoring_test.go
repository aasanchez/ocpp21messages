//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/setvariablemonitoring"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzSetVariableMonitoringRequest fuzzes the rules of setMonitoringData in
// setvariablemonitoring.NewRequest.
func FuzzSetVariableMonitoringRequest(f *testing.F) {
	const (
		monitoringDataMinItems = 1
	)

	f.Add(uint8(seedOneItem))
	f.Add(uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			monitoringDataCount uint8,
		) {
			fields := sample.SetVariableMonitoringRequest()

			var failing []string

			fields.SetMonitoringData = slices.Repeat(
				[]types.SetMonitoringDataType{
					fields.SetMonitoringData[firstItem],
				},
				int(monitoringDataCount),
			)
			failing = failIf(
				failing,
				"setMonitoringData",
				int(monitoringDataCount) < monitoringDataMinItems,
			)

			_, err := setvariablemonitoring.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzSetVariableMonitoringResponse fuzzes the rules of setMonitoringResult in
// setvariablemonitoring.NewResponse.
func FuzzSetVariableMonitoringResponse(f *testing.F) {
	const (
		monitoringResultMinItems = 1
	)

	f.Add(uint8(seedOneItem))
	f.Add(uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			monitoringResultCount uint8,
		) {
			fields := sample.SetVariableMonitoringResponse()

			var failing []string

			fields.SetMonitoringResult = slices.Repeat(
				[]types.SetMonitoringResultType{
					fields.SetMonitoringResult[firstItem],
				},
				int(monitoringResultCount),
			)
			failing = failIf(
				failing,
				"setMonitoringResult",
				int(monitoringResultCount) < monitoringResultMinItems,
			)

			_, err := setvariablemonitoring.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
