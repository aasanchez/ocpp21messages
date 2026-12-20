//go:build !functional && !integration

package securityeventnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/securityeventnotification"
)

// BenchmarkNew measures the constructors of SecurityEventNotification, with
// every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SecurityEventNotificationRequest,
		testutil.NoError(securityeventnotification.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.SecurityEventNotificationResponse,
		testutil.NoError(securityeventnotification.NewResponse),
	))
}
