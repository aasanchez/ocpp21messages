//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/cleardercontrol"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzClearDERControlRequest fuzzes the rules of controlType in
// cleardercontrol.NewRequest.
func FuzzClearDERControlRequest(f *testing.F) {
	f.Add(string(types.DERControlEnumTypeEnterService))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			controlType string,
		) {
			fields := sample.ClearDERControlRequest()

			var failing []string

			controlTypeItem := types.DERControlEnumType(controlType)
			controlTypeBad := !controlTypeItem.IsValid()
			fields.ControlType = &controlTypeItem
			failing = failIf(failing, "controlType", controlTypeBad)

			_, err := cleardercontrol.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzClearDERControlResponse fuzzes the rules of status in
// cleardercontrol.NewResponse.
func FuzzClearDERControlResponse(f *testing.F) {
	f.Add(string(types.DERControlStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ClearDERControlResponse()

			var failing []string

			statusItem := types.DERControlStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := cleardercontrol.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
