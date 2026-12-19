//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/clearvariablemonitoring"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzClearVariableMonitoringRequest fuzzes the rules of id in
// clearvariablemonitoring.NewRequest.
func FuzzClearVariableMonitoringRequest(f *testing.F) {
	const (
		idValueMin      = 0
		idValueBelowMin = -1
		idValueMinItems = 1
	)

	f.Add(idValueMin, uint8(seedOneItem))
	f.Add(idValueBelowMin, uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			idValue int,
			idValueCount uint8,
		) {
			fields := sample.ClearVariableMonitoringRequest()

			var failing []string

			idValueItem := integerOrSkip(t, idValue)
			idValueBad := idValue < idValueMin
			fields.Id = slices.Repeat(
				[]types.Integer{idValueItem},
				int(idValueCount),
			)
			failing = failIf(failing, "id", int(idValueCount) < idValueMinItems)
			failing = failIf(
				failing,
				"id",
				idValueBad && idValueCount > seedNoItems,
			)

			_, err := clearvariablemonitoring.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzClearVariableMonitoringResponse fuzzes the rules of clearMonitoringResult
// in clearvariablemonitoring.NewResponse.
func FuzzClearVariableMonitoringResponse(f *testing.F) {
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
			fields := sample.ClearVariableMonitoringResponse()

			var failing []string

			fields.ClearMonitoringResult = slices.Repeat(
				[]types.ClearMonitoringResultType{
					fields.ClearMonitoringResult[firstItem],
				},
				int(monitoringResultCount),
			)
			failing = failIf(
				failing,
				"clearMonitoringResult",
				int(monitoringResultCount) < monitoringResultMinItems,
			)

			_, err := clearvariablemonitoring.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
