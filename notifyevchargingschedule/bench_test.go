//go:build !functional && !integration

package notifyevchargingschedule_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyevchargingschedule"
)

// BenchmarkNew measures the constructors of NotifyEVChargingSchedule, with
// every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyEVChargingScheduleRequest,
		notifyevchargingschedule.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyEVChargingScheduleResponse,
		notifyevchargingschedule.NewResponse,
	))
}
