//go:build !functional && !integration

package unlockconnector_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/unlockconnector"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		evseIdNumber      = 1
		connectorIdNumber = 1
	)

	evseId, err := types.NewInteger(evseIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	connectorId, err := types.NewInteger(connectorIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := unlockconnector.NewRequest(unlockconnector.RequestFields{
		EvseId:      evseId,
		ConnectorId: connectorId,
		CustomData:  nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("evseId:", request.EvseId())
	fmt.Println("connectorId:", request.ConnectorId())
	// Output:
	// evseId: 1
	// connectorId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := unlockconnector.NewResponse(unlockconnector.ResponseFields{
		Status:     types.UnlockStatusEnumTypeUnlocked,
		StatusInfo: nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Unlocked
}
