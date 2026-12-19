//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/getvariables"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzGetVariablesRequest fuzzes the rules of getVariableData in
// getvariables.NewRequest.
func FuzzGetVariablesRequest(f *testing.F) {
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
			fields := sample.GetVariablesRequest()

			var failing []string

			fields.GetVariableData = slices.Repeat(
				[]types.GetVariableDataType{fields.GetVariableData[firstItem]},
				int(variableDataCount),
			)
			failing = failIf(
				failing,
				"getVariableData",
				int(variableDataCount) < variableDataMinItems,
			)

			_, err := getvariables.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetVariablesResponse fuzzes the rules of getVariableResult in
// getvariables.NewResponse.
func FuzzGetVariablesResponse(f *testing.F) {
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
			fields := sample.GetVariablesResponse()

			var failing []string

			fields.GetVariableResult = slices.Repeat(
				[]types.GetVariableResultType{
					fields.GetVariableResult[firstItem],
				},
				int(variableResultCount),
			)
			failing = failIf(
				failing,
				"getVariableResult",
				int(variableResultCount) < variableResultMinItems,
			)

			_, err := getvariables.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
