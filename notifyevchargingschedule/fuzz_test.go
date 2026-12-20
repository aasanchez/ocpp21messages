//go:build !functional && !integration

package notifyevchargingschedule_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyevchargingschedule"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzNotifyEVChargingScheduleRequest fuzzes the rules of evseId and
// selectedChargingScheduleId in notifyevchargingschedule.NewRequest.
func FuzzNotifyEVChargingScheduleRequest(f *testing.F) {
	const (
		evseIdMin          = 1
		evseIdBelowMin     = 0
		scheduleIdMin      = 0
		scheduleIdBelowMin = -1
	)

	f.Add(evseIdMin, scheduleIdMin)
	f.Add(evseIdBelowMin, scheduleIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
			scheduleId int,
		) {
			fields := sample.NotifyEVChargingScheduleRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)
			scheduleIdItem := integerOrSkip(t, scheduleId)
			scheduleIdBad := scheduleId < scheduleIdMin
			fields.SelectedChargingScheduleId = &scheduleIdItem
			failing = failIf(
				failing,
				"selectedChargingScheduleId",
				scheduleIdBad,
			)

			_, err := notifyevchargingschedule.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzNotifyEVChargingScheduleResponse fuzzes the rules of status in
// notifyevchargingschedule.NewResponse.
func FuzzNotifyEVChargingScheduleResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.NotifyEVChargingScheduleResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := notifyevchargingschedule.NewResponse(fields)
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
