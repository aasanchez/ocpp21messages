//go:build !functional && !integration

package notifyevent_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyevent"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzNotifyEventRequest fuzzes the rules of seqNo and eventData in
// notifyevent.NewRequest.
func FuzzNotifyEventRequest(f *testing.F) {
	const (
		seqNoMin          = 0
		seqNoBelowMin     = -1
		eventDataMinItems = 1
	)

	f.Add(seqNoMin, uint8(seedOneItem))
	f.Add(seqNoBelowMin, uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			seqNo int,
			eventDataCount uint8,
		) {
			fields := sample.NotifyEventRequest()

			var failing []string

			seqNoItem := integerOrSkip(t, seqNo)
			seqNoBad := seqNo < seqNoMin
			fields.SeqNo = seqNoItem
			failing = failIf(failing, "seqNo", seqNoBad)
			fields.EventData = slices.Repeat(
				[]types.EventDataType{fields.EventData[firstItem]},
				int(eventDataCount),
			)
			failing = failIf(
				failing,
				"eventData",
				int(eventDataCount) < eventDataMinItems,
			)

			_, err := notifyevent.NewRequest(fields)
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
