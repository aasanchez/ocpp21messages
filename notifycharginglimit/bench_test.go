//go:build !functional && !integration

package notifycharginglimit_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifycharginglimit"
)

// BenchmarkNew measures the constructors of NotifyChargingLimit, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyChargingLimitRequest,
		notifycharginglimit.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyChargingLimitResponse,
		testutil.NoError(notifycharginglimit.NewResponse),
	))
}
