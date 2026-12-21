//go:build !functional && !integration

package statusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/statusnotification"
)

// BenchmarkNew measures the constructors of StatusNotification, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.StatusNotificationRequest,
		statusnotification.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.StatusNotificationResponse,
		testutil.NoError(statusnotification.NewResponse),
	))
}
