//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/cleardisplaymessage"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzClearDisplayMessageRequest fuzzes the rules of id in
// cleardisplaymessage.NewRequest.
func FuzzClearDisplayMessageRequest(f *testing.F) {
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
			fields := sample.ClearDisplayMessageRequest()

			var failing []string

			idValueItem := integerOrSkip(t, idValue)
			idValueBad := idValue < idValueMin
			fields.Id = idValueItem
			failing = failIf(failing, "id", idValueBad)

			_, err := cleardisplaymessage.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzClearDisplayMessageResponse fuzzes the rules of status in
// cleardisplaymessage.NewResponse.
func FuzzClearDisplayMessageResponse(f *testing.F) {
	f.Add(string(types.ClearMessageStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ClearDisplayMessageResponse()

			var failing []string

			statusItem := types.ClearMessageStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := cleardisplaymessage.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
