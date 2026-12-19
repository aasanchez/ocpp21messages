//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/sendlocallist"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzSendLocalListRequest fuzzes the rules of updateType in
// sendlocallist.NewRequest.
func FuzzSendLocalListRequest(f *testing.F) {
	f.Add(string(types.UpdateEnumTypeDifferential))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			updateType string,
		) {
			fields := sample.SendLocalListRequest()

			var failing []string

			updateTypeItem := types.UpdateEnumType(updateType)
			updateTypeBad := !updateTypeItem.IsValid()
			fields.UpdateType = updateTypeItem
			failing = failIf(failing, "updateType", updateTypeBad)

			_, err := sendlocallist.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzSendLocalListResponse fuzzes the rules of status in
// sendlocallist.NewResponse.
func FuzzSendLocalListResponse(f *testing.F) {
	f.Add(string(types.SendLocalListStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.SendLocalListResponse()

			var failing []string

			statusItem := types.SendLocalListStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := sendlocallist.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
