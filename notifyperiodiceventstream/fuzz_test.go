//go:build !functional && !integration

package notifyperiodiceventstream_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyperiodiceventstream"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzNotifyPeriodicEventStreamRequest fuzzes the rules of id, pending and data
// in notifyperiodiceventstream.NewRequest.
func FuzzNotifyPeriodicEventStreamRequest(f *testing.F) {
	const (
		idValueMin      = 0
		idValueBelowMin = -1
		pendingMin      = 0
		pendingBelowMin = -1
		dataMinItems    = 1
	)

	f.Add(idValueMin, pendingMin, uint8(seedOneItem))
	f.Add(idValueBelowMin, pendingBelowMin, uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			idValue int,
			pending int,
			dataCount uint8,
		) {
			fields := sample.NotifyPeriodicEventStreamRequest()

			var failing []string

			idValueItem := integerOrSkip(t, idValue)
			idValueBad := idValue < idValueMin
			fields.Id = idValueItem
			failing = failIf(failing, "id", idValueBad)
			pendingItem := integerOrSkip(t, pending)
			pendingBad := pending < pendingMin
			fields.Pending = pendingItem
			failing = failIf(failing, "pending", pendingBad)
			fields.Data = slices.Repeat(
				[]types.StreamDataElementType{fields.Data[firstItem]},
				int(dataCount),
			)
			failing = failIf(failing, "data", int(dataCount) < dataMinItems)

			_, err := notifyperiodiceventstream.NewRequest(fields)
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

// integerOrSkip returns the Integer for value, or skips the input when
// value is outside the range of the OCPP integer type.
func integerOrSkip(t *testing.T, value int) types.Integer {
	t.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		t.Skip()
	}

	return integer
}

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
