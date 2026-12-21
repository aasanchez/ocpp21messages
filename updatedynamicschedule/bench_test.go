//go:build !functional && !integration

package updatedynamicschedule_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/updatedynamicschedule"
)

// BenchmarkNew measures the constructors of UpdateDynamicSchedule, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.UpdateDynamicScheduleRequest,
		testutil.NoError(updatedynamicschedule.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.UpdateDynamicScheduleResponse,
		updatedynamicschedule.NewResponse,
	))
}
