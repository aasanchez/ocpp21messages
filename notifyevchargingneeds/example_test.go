//go:build !functional && !integration

package notifyevchargingneeds_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifyevchargingneeds"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		evseIdNumber = 1
	)

	evseId, err := types.NewInteger(evseIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	requestedEnergyTransfer := types.EnergyTransferModeEnumTypeACsinglephase

	chargingNeeds, err := types.NewChargingNeedsType(
		types.ChargingNeedsTypeFields{
			RequestedEnergyTransfer: requestedEnergyTransfer,
			AvailableEnergyTransfer: nil,
			ControlMode:             nil,
			MobilityNeedsMode:       nil,
			DepartureTime:           nil,
			V2xChargingParameters:   nil,
			DcChargingParameters:    nil,
			AcChargingParameters:    nil,
			EvEnergyOffer:           nil,
			DerChargingParameters:   nil,
			CustomData:              nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifyevchargingneeds.NewRequest(
		notifyevchargingneeds.RequestFields{
			EvseId:            evseId,
			MaxScheduleTuples: nil,
			Timestamp:         nil,
			ChargingNeeds:     chargingNeeds,
			CustomData:        nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("evseId:", request.EvseId())
	fmt.Println("chargingNeeds:", request.ChargingNeeds())
	// Output:
	// evseId: 1
	// chargingNeeds: ChargingNeedsType{requestedEnergyTransfer: AC_single_phase}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.NotifyEVChargingNeedsStatusEnumTypeAccepted

	response, err := notifyevchargingneeds.NewResponse(
		notifyevchargingneeds.ResponseFields{
			Status:     status,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
