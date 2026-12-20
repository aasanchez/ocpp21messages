//go:build !functional && !integration

package publishfirmware_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/publishfirmware"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzPublishFirmwareRequest fuzzes the rules of retries, requestId and
// retryInterval in publishfirmware.NewRequest.
func FuzzPublishFirmwareRequest(f *testing.F) {
	const (
		retriesMin            = 0
		retriesBelowMin       = -1
		requestIdMin          = 0
		requestIdBelowMin     = -1
		retryIntervalMin      = 0
		retryIntervalBelowMin = -1
	)

	f.Add(retriesMin, requestIdMin, retryIntervalMin)
	f.Add(retriesBelowMin, requestIdBelowMin, retryIntervalBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			retries int,
			requestId int,
			retryInterval int,
		) {
			fields := sample.PublishFirmwareRequest()

			var failing []string

			retriesItem := integerOrSkip(t, retries)
			retriesBad := retries < retriesMin
			fields.Retries = &retriesItem
			failing = failIf(failing, "retries", retriesBad)
			requestIdItem := integerOrSkip(t, requestId)
			requestIdBad := requestId < requestIdMin
			fields.RequestId = requestIdItem
			failing = failIf(failing, "requestId", requestIdBad)
			retryIntervalItem := integerOrSkip(t, retryInterval)
			retryIntervalBad := retryInterval < retryIntervalMin
			fields.RetryInterval = &retryIntervalItem
			failing = failIf(failing, "retryInterval", retryIntervalBad)

			_, err := publishfirmware.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzPublishFirmwareResponse fuzzes the rules of status in
// publishfirmware.NewResponse.
func FuzzPublishFirmwareResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.PublishFirmwareResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := publishfirmware.NewResponse(fields)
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
