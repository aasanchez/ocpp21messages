//go:build !functional && !integration

package pulldynamicscheduleupdate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate"
)

// BenchmarkNew measures the constructors of PullDynamicScheduleUpdate, with
// every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.PullDynamicScheduleUpdateRequest,
		testutil.NoError(pulldynamicscheduleupdate.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.PullDynamicScheduleUpdateResponse,
		pulldynamicscheduleupdate.NewResponse,
	))
}
