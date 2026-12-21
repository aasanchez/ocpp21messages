//go:build !functional && !integration

package setvariablemonitoring_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/setvariablemonitoring"
	types "github.com/evcorehq/ocpp21types"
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

const (
	// seedOneItem is a list with one item.
	seedOneItem = 1
	// seedNoItems is an empty list.
	seedNoItems = 0
	// firstItem is the index of the first item of a list.
	firstItem = 0
)

// failIf returns failing with field added when broken is true.
//
//nolint:revive // broken is the result of a rule, not a mode.
func failIf(failing []string, field string, broken bool) []string {
	if broken && !slices.Contains(failing, field) {
		return append(failing, field)
	}

	return failing
}

// requireFailing fails the test unless err is nil when failing is nil,
// and otherwise holds a [*types.ValidationError] for each field of failing
// and none for another field.
func requireFailing(t *testing.T, err error, failing []string) {
	t.Helper()

	if failing == nil {
		if err != nil {
			t.Fatalf("error = %v, want nil", err)
		}

		return
	}

	seen := failingSeen(t, err, failing)

	for _, field := range failing {
		if !seen[field] {
			t.Fatalf("error = %v, want an error for %q", err, field)
		}
	}
}

// failingSeen returns the fields of failing that err has an error for,
// and fails the test for an error of another field.
func failingSeen(t *testing.T, err error, failing []string) map[string]bool {
	t.Helper()

	seen := map[string]bool{}

	for _, validationErr := range types.ValidationErrors(err) {
		field := owner(validationErr.Field, failing)
		if field == "" {
			t.Fatalf("Field = %q, want one of %q", validationErr.Field, failing)
		}

		seen[field] = true
	}

	return seen
}

// owner returns the field of failing that path is, or is inside, and ""
// when there is none.
func owner(path string, failing []string) string {
	for _, field := range failing {
		if path == field ||
			strings.HasPrefix(path, field+".") ||
			strings.HasPrefix(path, field+"[") {
			return field
		}
	}

	return ""
}
