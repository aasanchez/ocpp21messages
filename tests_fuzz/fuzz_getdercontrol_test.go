//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/getdercontrol"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzGetDERControlRequest fuzzes the rules of controlType in
// getdercontrol.NewRequest.
func FuzzGetDERControlRequest(f *testing.F) {
	f.Add(string(types.DERControlEnumTypeEnterService))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			controlType string,
		) {
			fields := sample.GetDERControlRequest()

			var failing []string

			controlTypeItem := types.DERControlEnumType(controlType)
			controlTypeBad := !controlTypeItem.IsValid()
			fields.ControlType = &controlTypeItem
			failing = failIf(failing, "controlType", controlTypeBad)

			_, err := getdercontrol.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetDERControlResponse fuzzes the rules of status in
// getdercontrol.NewResponse.
func FuzzGetDERControlResponse(f *testing.F) {
	f.Add(string(types.DERControlStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetDERControlResponse()

			var failing []string

			statusItem := types.DERControlStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getdercontrol.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
