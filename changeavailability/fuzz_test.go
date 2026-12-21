//go:build !functional && !integration

package changeavailability_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/changeavailability"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzChangeAvailabilityRequest fuzzes the rules of operationalStatus in
// changeavailability.NewRequest.
func FuzzChangeAvailabilityRequest(f *testing.F) {
	f.Add(string(types.OperationalStatusEnumTypeInoperative))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			operationalStatus string,
		) {
			fields := sample.ChangeAvailabilityRequest()

			var failing []string

			operationalStatusItem := types.OperationalStatusEnumType(
				operationalStatus,
			)
			operationalStatusBad := !operationalStatusItem.IsValid()
			fields.OperationalStatus = operationalStatusItem
			failing = failIf(failing, "operationalStatus", operationalStatusBad)

			_, err := changeavailability.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzChangeAvailabilityResponse fuzzes the rules of status in
// changeavailability.NewResponse.
func FuzzChangeAvailabilityResponse(f *testing.F) {
	f.Add(string(types.ChangeAvailabilityStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ChangeAvailabilityResponse()

			var failing []string

			statusItem := types.ChangeAvailabilityStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := changeavailability.NewResponse(fields)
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
