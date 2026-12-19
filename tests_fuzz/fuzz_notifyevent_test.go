//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifyevent"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzNotifyEventRequest fuzzes the rules of seqNo and eventData in
// notifyevent.NewRequest.
func FuzzNotifyEventRequest(f *testing.F) {
	const (
		seqNoMin          = 0
		seqNoBelowMin     = -1
		eventDataMinItems = 1
	)

	f.Add(seqNoMin, uint8(seedOneItem))
	f.Add(seqNoBelowMin, uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			seqNo int,
			eventDataCount uint8,
		) {
			fields := sample.NotifyEventRequest()

			var failing []string

			seqNoItem := integerOrSkip(t, seqNo)
			seqNoBad := seqNo < seqNoMin
			fields.SeqNo = seqNoItem
			failing = failIf(failing, "seqNo", seqNoBad)
			fields.EventData = slices.Repeat(
				[]types.EventDataType{fields.EventData[firstItem]},
				int(eventDataCount),
			)
			failing = failIf(
				failing,
				"eventData",
				int(eventDataCount) < eventDataMinItems,
			)

			_, err := notifyevent.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
