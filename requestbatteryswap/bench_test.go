//go:build !functional && !integration

package requestbatteryswap_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/requestbatteryswap"
)

// BenchmarkNew measures the constructors of RequestBatterySwap, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.RequestBatterySwapRequest,
		testutil.NoError(requestbatteryswap.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.RequestBatterySwapResponse,
		requestbatteryswap.NewResponse,
	))
}
