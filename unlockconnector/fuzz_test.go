//go:build !functional && !integration

package unlockconnector_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/unlockconnector"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzUnlockConnectorRequest fuzzes the rules of evseId and connectorId in
// unlockconnector.NewRequest.
func FuzzUnlockConnectorRequest(f *testing.F) {
	const (
		evseIdMin           = 0
		evseIdBelowMin      = -1
		connectorIdMin      = 0
		connectorIdBelowMin = -1
	)

	f.Add(evseIdMin, connectorIdMin)
	f.Add(evseIdBelowMin, connectorIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
			connectorId int,
		) {
			fields := sample.UnlockConnectorRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)
			connectorIdItem := integerOrSkip(t, connectorId)
			connectorIdBad := connectorId < connectorIdMin
			fields.ConnectorId = connectorIdItem
			failing = failIf(failing, "connectorId", connectorIdBad)

			_, err := unlockconnector.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzUnlockConnectorResponse fuzzes the rules of status in
// unlockconnector.NewResponse.
func FuzzUnlockConnectorResponse(f *testing.F) {
	f.Add(string(types.UnlockStatusEnumTypeUnlocked))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.UnlockConnectorResponse()

			var failing []string

			statusItem := types.UnlockStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := unlockconnector.NewResponse(fields)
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
