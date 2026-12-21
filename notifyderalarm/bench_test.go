//go:build !functional && !integration

package notifyderalarm_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyderalarm"
)

// BenchmarkNew measures the constructors of NotifyDERAlarm, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyDERAlarmRequest,
		notifyderalarm.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyDERAlarmResponse,
		testutil.NoError(notifyderalarm.NewResponse),
	))
}
