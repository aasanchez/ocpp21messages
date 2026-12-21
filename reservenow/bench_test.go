//go:build !functional && !integration

package reservenow_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/reservenow"
)

// BenchmarkNew measures the constructors of ReserveNow, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ReserveNowRequest,
		reservenow.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.ReserveNowResponse,
		reservenow.NewResponse,
	))
}
