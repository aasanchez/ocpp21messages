//go:build !functional && !integration

package reservationstatusupdate_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/reservationstatusupdate"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzReservationStatusUpdateRequest fuzzes the rules of reservationId and
// reservationUpdateStatus in reservationstatusupdate.NewRequest.
func FuzzReservationStatusUpdateRequest(f *testing.F) {
	const (
		reservationIdMin      = 0
		reservationIdBelowMin = -1
	)

	f.Add(
		reservationIdMin,
		string(types.ReservationUpdateStatusEnumTypeExpired),
	)
	f.Add(reservationIdBelowMin, seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			reservationId int,
			updateStatus string,
		) {
			fields := sample.ReservationStatusUpdateRequest()

			var failing []string

			reservationIdItem := integerOrSkip(t, reservationId)
			reservationIdBad := reservationId < reservationIdMin
			fields.ReservationId = reservationIdItem
			failing = failIf(failing, "reservationId", reservationIdBad)
			updateStatusItem := types.ReservationUpdateStatusEnumType(
				updateStatus,
			)
			updateStatusBad := !updateStatusItem.IsValid()
			fields.ReservationUpdateStatus = updateStatusItem
			failing = failIf(
				failing,
				"reservationUpdateStatus",
				updateStatusBad,
			)

			_, err := reservationstatusupdate.NewRequest(fields)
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
