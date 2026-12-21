//go:build !functional && !integration

package reservenow_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/reservenow"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzReserveNowRequest fuzzes the rules of id and evseId in
// reservenow.NewRequest.
func FuzzReserveNowRequest(f *testing.F) {
	const (
		idValueMin      = 0
		idValueBelowMin = -1
		evseIdMin       = 0
		evseIdBelowMin  = -1
	)

	f.Add(idValueMin, evseIdMin)
	f.Add(idValueBelowMin, evseIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			idValue int,
			evseId int,
		) {
			fields := sample.ReserveNowRequest()

			var failing []string

			idValueItem := integerOrSkip(t, idValue)
			idValueBad := idValue < idValueMin
			fields.Id = idValueItem
			failing = failIf(failing, "id", idValueBad)
			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = &evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := reservenow.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzReserveNowResponse fuzzes the rules of status in reservenow.NewResponse.
func FuzzReserveNowResponse(f *testing.F) {
	f.Add(string(types.ReserveNowStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ReserveNowResponse()

			var failing []string

			statusItem := types.ReserveNowStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := reservenow.NewResponse(fields)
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
