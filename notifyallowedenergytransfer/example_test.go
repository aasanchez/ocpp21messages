//go:build !functional && !integration

package notifyallowedenergytransfer_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	transactionId, err := types.NewIdentifierString36("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	allowedEnergyTransfer := types.EnergyTransferModeEnumTypeACsinglephase

	request, err := notifyallowedenergytransfer.NewRequest(
		notifyallowedenergytransfer.RequestFields{
			TransactionId: transactionId,
			AllowedEnergyTransfer: []types.EnergyTransferModeEnumType{
				allowedEnergyTransfer,
			},
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("transactionId:", request.TransactionId())
	// Output:
	// transactionId: example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.NotifyAllowedEnergyTransferStatusEnumTypeAccepted

	response, err := notifyallowedenergytransfer.NewResponse(
		notifyallowedenergytransfer.ResponseFields{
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
