//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/closeperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
)

// FuzzClosePeriodicEventStreamRequest fuzzes the rules of id in
// closeperiodiceventstream.NewRequest.
func FuzzClosePeriodicEventStreamRequest(f *testing.F) {
	const (
		idValueMin      = 0
		idValueBelowMin = -1
	)

	f.Add(idValueMin)
	f.Add(idValueBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			idValue int,
		) {
			fields := sample.ClosePeriodicEventStreamRequest()

			var failing []string

			idValueItem := integerOrSkip(t, idValue)
			idValueBad := idValue < idValueMin
			fields.Id = idValueItem
			failing = failIf(failing, "id", idValueBad)

			_, err := closeperiodiceventstream.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
