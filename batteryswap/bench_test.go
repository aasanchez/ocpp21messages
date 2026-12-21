//go:build !functional && !integration

package batteryswap_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/batteryswap"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of BatterySwap, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.BatterySwapRequest,
		batteryswap.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.BatterySwapResponse,
		testutil.NoError(batteryswap.NewResponse),
	))
}
