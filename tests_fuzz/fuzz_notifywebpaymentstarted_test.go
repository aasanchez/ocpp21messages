//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifywebpaymentstarted"
)

// FuzzNotifyWebPaymentStartedRequest fuzzes the rules of evseId in
// notifywebpaymentstarted.NewRequest.
func FuzzNotifyWebPaymentStartedRequest(f *testing.F) {
	const (
		evseIdMin      = 0
		evseIdBelowMin = -1
	)

	f.Add(evseIdMin)
	f.Add(evseIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
		) {
			fields := sample.NotifyWebPaymentStartedRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)

			_, err := notifywebpaymentstarted.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
