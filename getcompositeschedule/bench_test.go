//go:build !functional && !integration

package getcompositeschedule_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getcompositeschedule"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetCompositeSchedule, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetCompositeScheduleRequest,
		getcompositeschedule.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetCompositeScheduleResponse,
		getcompositeschedule.NewResponse,
	))
}
