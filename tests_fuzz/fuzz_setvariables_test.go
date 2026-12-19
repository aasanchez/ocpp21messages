//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/setvariables"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzSetVariablesRequest fuzzes the rules of setVariableData in
// setvariables.NewRequest.
func FuzzSetVariablesRequest(f *testing.F) {
	const (
		variableDataMinItems = 1
	)

	f.Add(uint8(seedOneItem))
	f.Add(uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			variableDataCount uint8,
		) {
			fields := sample.SetVariablesRequest()

			var failing []string

			fields.SetVariableData = slices.Repeat(
				[]types.SetVariableDataType{fields.SetVariableData[firstItem]},
				int(variableDataCount),
			)
			failing = failIf(
				failing,
				"setVariableData",
				int(variableDataCount) < variableDataMinItems,
			)

			_, err := setvariables.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzSetVariablesResponse fuzzes the rules of setVariableResult in
// setvariables.NewResponse.
func FuzzSetVariablesResponse(f *testing.F) {
	const (
		variableResultMinItems = 1
	)

	f.Add(uint8(seedOneItem))
	f.Add(uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			variableResultCount uint8,
		) {
			fields := sample.SetVariablesResponse()

			var failing []string

			fields.SetVariableResult = slices.Repeat(
				[]types.SetVariableResultType{
					fields.SetVariableResult[firstItem],
				},
				int(variableResultCount),
			)
			failing = failIf(
				failing,
				"setVariableResult",
				int(variableResultCount) < variableResultMinItems,
			)

			_, err := setvariables.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
