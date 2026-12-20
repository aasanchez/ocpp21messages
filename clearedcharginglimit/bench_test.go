//go:build !functional && !integration

package clearedcharginglimit_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/clearedcharginglimit"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of ClearedChargingLimit, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ClearedChargingLimitRequest,
		clearedcharginglimit.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.ClearedChargingLimitResponse,
		testutil.NoError(clearedcharginglimit.NewResponse),
	))
}
