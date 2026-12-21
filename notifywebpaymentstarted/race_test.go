//go:build !functional && !integration

package notifywebpaymentstarted_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifywebpaymentstarted"
)

// TestRace_NotifyWebPaymentStarted builds each part of NotifyWebPaymentStarted
// from its sample, then changes the fields that the caller passed in (one
// goroutine) while the other goroutines compare the message with a second one
// built from the same sample. A message that shared memory with its fields
// would fail.
func TestRace_NotifyWebPaymentStarted(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.NotifyWebPaymentStartedRequest,
			notifywebpaymentstarted.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.NotifyWebPaymentStartedResponse,
			testutil.NoError(notifywebpaymentstarted.NewResponse),
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
