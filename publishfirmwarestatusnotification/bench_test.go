//go:build !functional && !integration

package publishfirmwarestatusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification"
)

// BenchmarkNew measures the constructors of PublishFirmwareStatusNotification,
// with every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.PublishFirmwareStatusNotificationRequest,
		publishfirmwarestatusnotification.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.PublishFirmwareStatusNotificationResponse,
		testutil.NoError(publishfirmwarestatusnotification.NewResponse),
	))
}
