//go:build !functional && !integration

package batteryswap_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/batteryswap"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	types "github.com/evcorehq/ocpp21types"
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

const (
	// seedBogus is not a value of any enumeration.
	seedBogus = "Bogus"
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
