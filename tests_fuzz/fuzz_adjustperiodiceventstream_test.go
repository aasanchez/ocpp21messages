//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/adjustperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzAdjustPeriodicEventStreamRequest fuzzes the rules of id in
// adjustperiodiceventstream.NewRequest.
func FuzzAdjustPeriodicEventStreamRequest(f *testing.F) {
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
			fields := sample.AdjustPeriodicEventStreamRequest()

			var failing []string

			idValueItem := integerOrSkip(t, idValue)
			idValueBad := idValue < idValueMin
			fields.Id = idValueItem
			failing = failIf(failing, "id", idValueBad)

			_, err := adjustperiodiceventstream.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzAdjustPeriodicEventStreamResponse fuzzes the rules of status in
// adjustperiodiceventstream.NewResponse.
func FuzzAdjustPeriodicEventStreamResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.AdjustPeriodicEventStreamResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := adjustperiodiceventstream.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
