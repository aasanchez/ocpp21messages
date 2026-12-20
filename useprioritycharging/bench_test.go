//go:build !functional && !integration

package useprioritycharging_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/useprioritycharging"
)

// BenchmarkNew measures the constructors of UsePriorityCharging, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.UsePriorityChargingRequest,
		testutil.NoError(useprioritycharging.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.UsePriorityChargingResponse,
		useprioritycharging.NewResponse,
	))
}
