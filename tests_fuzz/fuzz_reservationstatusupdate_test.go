//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/reservationstatusupdate"
	types "github.com/aasanchez/ocpp21types"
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
