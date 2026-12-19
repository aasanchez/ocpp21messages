//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/cancelreservation"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzCancelReservationRequest fuzzes the rules of reservationId in
// cancelreservation.NewRequest.
func FuzzCancelReservationRequest(f *testing.F) {
	const (
		reservationIdMin      = 0
		reservationIdBelowMin = -1
	)

	f.Add(reservationIdMin)
	f.Add(reservationIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			reservationId int,
		) {
			fields := sample.CancelReservationRequest()

			var failing []string

			reservationIdItem := integerOrSkip(t, reservationId)
			reservationIdBad := reservationId < reservationIdMin
			fields.ReservationId = reservationIdItem
			failing = failIf(failing, "reservationId", reservationIdBad)

			_, err := cancelreservation.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzCancelReservationResponse fuzzes the rules of status in
// cancelreservation.NewResponse.
func FuzzCancelReservationResponse(f *testing.F) {
	f.Add(string(types.CancelReservationStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.CancelReservationResponse()

			var failing []string

			statusItem := types.CancelReservationStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := cancelreservation.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
