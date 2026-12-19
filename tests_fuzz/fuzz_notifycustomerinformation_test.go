//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifycustomerinformation"
)

// FuzzNotifyCustomerInformationRequest fuzzes the rules of seqNo and requestId
// in notifycustomerinformation.NewRequest.
func FuzzNotifyCustomerInformationRequest(f *testing.F) {
	const (
		seqNoMin          = 0
		seqNoBelowMin     = -1
		requestIdMin      = 0
		requestIdBelowMin = -1
	)

	f.Add(seqNoMin, requestIdMin)
	f.Add(seqNoBelowMin, requestIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			seqNo int,
			requestId int,
		) {
			fields := sample.NotifyCustomerInformationRequest()

			var failing []string

			seqNoItem := integerOrSkip(t, seqNo)
			seqNoBad := seqNo < seqNoMin
			fields.SeqNo = seqNoItem
			failing = failIf(failing, "seqNo", seqNoBad)
			requestIdItem := integerOrSkip(t, requestId)
			requestIdBad := requestId < requestIdMin
			fields.RequestId = requestIdItem
			failing = failIf(failing, "requestId", requestIdBad)

			_, err := notifycustomerinformation.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
