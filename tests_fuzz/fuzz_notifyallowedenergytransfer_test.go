//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifyallowedenergytransfer"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzNotifyAllowedEnergyTransferRequest fuzzes the rules of
// allowedEnergyTransfer in notifyallowedenergytransfer.NewRequest.
func FuzzNotifyAllowedEnergyTransferRequest(f *testing.F) {
	const (
		energyTransferMinItems = 1
	)

	f.Add(
		string(types.EnergyTransferModeEnumTypeACsinglephase),
		uint8(seedOneItem),
	)
	f.Add(seedBogus, uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			energyTransfer string,
			energyTransferCount uint8,
		) {
			fields := sample.NotifyAllowedEnergyTransferRequest()

			var failing []string

			energyTransferItem := types.EnergyTransferModeEnumType(
				energyTransfer,
			)
			energyTransferBad := !energyTransferItem.IsValid()
			fields.AllowedEnergyTransfer = slices.Repeat(
				[]types.EnergyTransferModeEnumType{energyTransferItem},
				int(energyTransferCount),
			)
			failing = failIf(
				failing,
				"allowedEnergyTransfer",
				int(energyTransferCount) < energyTransferMinItems,
			)
			failing = failIf(
				failing,
				"allowedEnergyTransfer",
				energyTransferBad && energyTransferCount > seedNoItems,
			)

			_, err := notifyallowedenergytransfer.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzNotifyAllowedEnergyTransferResponse fuzzes the rules of status in
// notifyallowedenergytransfer.NewResponse.
func FuzzNotifyAllowedEnergyTransferResponse(f *testing.F) {
	f.Add(string(types.NotifyAllowedEnergyTransferStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.NotifyAllowedEnergyTransferResponse()

			var failing []string

			statusItem := types.NotifyAllowedEnergyTransferStatusEnumType(
				status,
			)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := notifyallowedenergytransfer.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
