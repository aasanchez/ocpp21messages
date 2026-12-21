//go:build !functional && !integration

package cancelreservation_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/cancelreservation"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of CancelReservation, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.CancelReservationRequest,
		cancelreservation.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.CancelReservationResponse,
		cancelreservation.NewResponse,
	))
}
