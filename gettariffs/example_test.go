//go:build !functional && !integration

package gettariffs_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/gettariffs"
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

	request, err := gettariffs.NewRequest(gettariffs.RequestFields{
		EvseId:     evseId,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("evseId:", request.EvseId())
	// Output:
	// evseId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := gettariffs.NewResponse(gettariffs.ResponseFields{
		Status:            types.TariffGetStatusEnumTypeAccepted,
		TariffAssignments: nil,
		StatusInfo:        nil,
		CustomData:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
