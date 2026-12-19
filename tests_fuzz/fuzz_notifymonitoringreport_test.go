//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifymonitoringreport"
)

// FuzzNotifyMonitoringReportRequest fuzzes the rules of seqNo in
// notifymonitoringreport.NewRequest.
func FuzzNotifyMonitoringReportRequest(f *testing.F) {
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
			fields := sample.NotifyMonitoringReportRequest()

			var failing []string

			seqNoItem := integerOrSkip(t, seqNo)
			seqNoBad := seqNo < seqNoMin
			fields.SeqNo = seqNoItem
			failing = failIf(failing, "seqNo", seqNoBad)

			_, err := notifymonitoringreport.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
