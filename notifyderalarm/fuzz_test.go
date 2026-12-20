//go:build !functional && !integration

package notifyderalarm_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyderalarm"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzNotifyDERAlarmRequest fuzzes the rules of controlType and gridEventFault
// in notifyderalarm.NewRequest.
func FuzzNotifyDERAlarmRequest(f *testing.F) {
	f.Add(
		string(types.DERControlEnumTypeEnterService),
		string(types.GridEventFaultEnumTypeCurrentImbalance),
	)
	f.Add(seedBogus, seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			controlType string,
			eventFault string,
		) {
			fields := sample.NotifyDERAlarmRequest()

			var failing []string

			controlTypeItem := types.DERControlEnumType(controlType)
			controlTypeBad := !controlTypeItem.IsValid()
			fields.ControlType = controlTypeItem
			failing = failIf(failing, "controlType", controlTypeBad)
			eventFaultItem := types.GridEventFaultEnumType(eventFault)
			eventFaultBad := !eventFaultItem.IsValid()
			fields.GridEventFault = &eventFaultItem
			failing = failIf(failing, "gridEventFault", eventFaultBad)

			_, err := notifyderalarm.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

const (
	// seedBogus is not a value of any enumeration.
	seedBogus = "Bogus"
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
