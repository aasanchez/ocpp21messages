//go:build !functional && !integration

package logstatusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/logstatusnotification"
)

// BenchmarkNew measures the constructors of LogStatusNotification, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.LogStatusNotificationRequest,
		logstatusnotification.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.LogStatusNotificationResponse,
		testutil.NoError(logstatusnotification.NewResponse),
	))
}
