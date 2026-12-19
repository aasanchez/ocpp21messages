//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/setdercontrol"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzSetDERControlRequest fuzzes the rules of controlType in
// setdercontrol.NewRequest.
func FuzzSetDERControlRequest(f *testing.F) {
	f.Add(string(types.DERControlEnumTypeEnterService))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			controlType string,
		) {
			fields := sample.SetDERControlRequest()

			var failing []string

			controlTypeItem := types.DERControlEnumType(controlType)
			controlTypeBad := !controlTypeItem.IsValid()
			fields.ControlType = controlTypeItem
			failing = failIf(failing, "controlType", controlTypeBad)

			_, err := setdercontrol.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzSetDERControlResponse fuzzes the rules of status and supersededIds in
// setdercontrol.NewResponse.
func FuzzSetDERControlResponse(f *testing.F) {
	const (
		iDsTooMany  = 25
		iDsMaxItems = 24
	)

	f.Add(string(types.DERControlStatusEnumTypeAccepted), uint8(seedOneItem))
	f.Add(seedBogus, uint8(iDsTooMany))

	f.Fuzz(
		func(
			t *testing.T,
			status string,
			iDsCount uint8,
		) {
			fields := sample.SetDERControlResponse()

			var failing []string

			statusItem := types.DERControlStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)
			fields.SupersededIds = slices.Repeat(
				[]types.IdentifierString36{fields.SupersededIds[firstItem]},
				int(iDsCount),
			)
			failing = failIf(
				failing,
				"supersededIds",
				int(iDsCount) > iDsMaxItems,
			)

			_, err := setdercontrol.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
