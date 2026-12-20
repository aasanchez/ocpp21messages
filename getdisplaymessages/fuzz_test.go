//go:build !functional && !integration

package getdisplaymessages_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/getdisplaymessages"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzGetDisplayMessagesRequest fuzzes the rules of id, priority and state in
// getdisplaymessages.NewRequest.
func FuzzGetDisplayMessagesRequest(f *testing.F) {
	const (
		idValueMin      = 0
		idValueBelowMin = -1
	)

	f.Add(
		idValueMin,
		string(types.MessagePriorityEnumTypeAlwaysFront),
		string(types.MessageStateEnumTypeCharging),
	)
	f.Add(idValueBelowMin, seedBogus, seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			idValue int,
			priority string,
			state string,
		) {
			fields := sample.GetDisplayMessagesRequest()

			var failing []string

			idValueItem := integerOrSkip(t, idValue)
			idValueBad := idValue < idValueMin
			fields.Id = []types.Integer{idValueItem}
			failing = failIf(failing, "id", idValueBad)
			priorityItem := types.MessagePriorityEnumType(priority)
			priorityBad := !priorityItem.IsValid()
			fields.Priority = &priorityItem
			failing = failIf(failing, "priority", priorityBad)
			stateItem := types.MessageStateEnumType(state)
			stateBad := !stateItem.IsValid()
			fields.State = &stateItem
			failing = failIf(failing, "state", stateBad)

			_, err := getdisplaymessages.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetDisplayMessagesResponse fuzzes the rules of status in
// getdisplaymessages.NewResponse.
func FuzzGetDisplayMessagesResponse(f *testing.F) {
	f.Add(string(types.GetDisplayMessagesStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetDisplayMessagesResponse()

			var failing []string

			statusItem := types.GetDisplayMessagesStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getdisplaymessages.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}

const (
	// seedBogus is not a value of any enumeration.
	seedBogus = "Bogus"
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
