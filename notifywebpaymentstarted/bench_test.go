//go:build !functional && !integration

package notifywebpaymentstarted_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifywebpaymentstarted"
)

// BenchmarkNew measures the constructors of NotifyWebPaymentStarted, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyWebPaymentStartedRequest,
		notifywebpaymentstarted.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyWebPaymentStartedResponse,
		testutil.NoError(notifywebpaymentstarted.NewResponse),
	))
}
