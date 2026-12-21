//go:build !functional && !integration

package reservationstatusupdate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/reservationstatusupdate"
)

// BenchmarkNew measures the constructors of ReservationStatusUpdate, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ReservationStatusUpdateRequest,
		reservationstatusupdate.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.ReservationStatusUpdateResponse,
		testutil.NoError(reservationstatusupdate.NewResponse),
	))
}
