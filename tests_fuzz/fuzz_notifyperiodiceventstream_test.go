//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifyperiodiceventstream"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzNotifyPeriodicEventStreamRequest fuzzes the rules of id, pending and data
// in notifyperiodiceventstream.NewRequest.
func FuzzNotifyPeriodicEventStreamRequest(f *testing.F) {
	const (
		idValueMin      = 0
		idValueBelowMin = -1
		pendingMin      = 0
		pendingBelowMin = -1
		dataMinItems    = 1
	)

	f.Add(idValueMin, pendingMin, uint8(seedOneItem))
	f.Add(idValueBelowMin, pendingBelowMin, uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			idValue int,
			pending int,
			dataCount uint8,
		) {
			fields := sample.NotifyPeriodicEventStreamRequest()

			var failing []string

			idValueItem := integerOrSkip(t, idValue)
			idValueBad := idValue < idValueMin
			fields.Id = idValueItem
			failing = failIf(failing, "id", idValueBad)
			pendingItem := integerOrSkip(t, pending)
			pendingBad := pending < pendingMin
			fields.Pending = pendingItem
			failing = failIf(failing, "pending", pendingBad)
			fields.Data = slices.Repeat(
				[]types.StreamDataElementType{fields.Data[firstItem]},
				int(dataCount),
			)
			failing = failIf(failing, "data", int(dataCount) < dataMinItems)

			_, err := notifyperiodiceventstream.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
