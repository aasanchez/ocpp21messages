//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifyreport"
)

// FuzzNotifyReportRequest fuzzes the rules of seqNo in notifyreport.NewRequest.
func FuzzNotifyReportRequest(f *testing.F) {
	const (
		seqNoMin      = 0
		seqNoBelowMin = -1
	)

	f.Add(seqNoMin)
	f.Add(seqNoBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			seqNo int,
		) {
			fields := sample.NotifyReportRequest()

			var failing []string

			seqNoItem := integerOrSkip(t, seqNo)
			seqNoBad := seqNo < seqNoMin
			fields.SeqNo = seqNoItem
			failing = failIf(failing, "seqNo", seqNoBad)

			_, err := notifyreport.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
