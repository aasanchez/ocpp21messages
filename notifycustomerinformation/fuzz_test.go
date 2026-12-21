//go:build !functional && !integration

package notifycustomerinformation_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifycustomerinformation"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzNotifyCustomerInformationRequest fuzzes the rules of seqNo and requestId
// in notifycustomerinformation.NewRequest.
func FuzzNotifyCustomerInformationRequest(f *testing.F) {
	const (
		seqNoMin          = 0
		seqNoBelowMin     = -1
		requestIdMin      = 0
		requestIdBelowMin = -1
	)

	f.Add(seqNoMin, requestIdMin)
	f.Add(seqNoBelowMin, requestIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			seqNo int,
			requestId int,
		) {
			fields := sample.NotifyCustomerInformationRequest()

			var failing []string

			seqNoItem := integerOrSkip(t, seqNo)
			seqNoBad := seqNo < seqNoMin
			fields.SeqNo = seqNoItem
			failing = failIf(failing, "seqNo", seqNoBad)
			requestIdItem := integerOrSkip(t, requestId)
			requestIdBad := requestId < requestIdMin
			fields.RequestId = requestIdItem
			failing = failIf(failing, "requestId", requestIdBad)

			_, err := notifycustomerinformation.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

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
