//go:build !functional && !integration

package firmwarestatusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of FirmwareStatusNotification, with
// every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.FirmwareStatusNotificationRequest,
		firmwarestatusnotification.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.FirmwareStatusNotificationResponse,
		testutil.NoError(firmwarestatusnotification.NewResponse),
	))
}
