//go:build !functional && !integration

package vatnumbervalidation_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/vatnumbervalidation"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	vatNumber, err := types.NewString20("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := vatnumbervalidation.NewRequest(
		vatnumbervalidation.RequestFields{
			VatNumber:  vatNumber,
			EvseId:     nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("vatNumber:", request.VatNumber())
	// Output:
	// vatNumber: example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	vatNumber, err := types.NewString20("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := vatnumbervalidation.NewResponse(
		vatnumbervalidation.ResponseFields{
			VatNumber:  vatNumber,
			EvseId:     nil,
			Status:     types.GenericStatusEnumTypeAccepted,
			Company:    nil,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("vatNumber:", response.VatNumber())
	fmt.Println("status:", response.Status())
	// Output:
	// vatNumber: example
	// status: Accepted
}
