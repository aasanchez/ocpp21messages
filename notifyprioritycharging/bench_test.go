//go:build !functional && !integration

package notifyprioritycharging_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyprioritycharging"
)

// BenchmarkNew measures the constructors of NotifyPriorityCharging, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyPriorityChargingRequest,
		testutil.NoError(notifyprioritycharging.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyPriorityChargingResponse,
		testutil.NoError(notifyprioritycharging.NewResponse),
	))
}
