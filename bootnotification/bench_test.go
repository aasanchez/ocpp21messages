//go:build !functional && !integration

package bootnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of BootNotification, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.BootNotificationRequest,
		bootnotification.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.BootNotificationResponse,
		bootnotification.NewResponse,
	))
}
