//go:build !functional && !integration

package requestbatteryswap_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/requestbatteryswap"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		requestIdNumber = 1
	)

	requestId, err := types.NewInteger(requestIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	idToken, err := types.NewIdentifierString255("04A1B2C3")
	if err != nil {
		fmt.Println(err)

		return
	}

	typ, err := types.NewString20("ISO14443")
	if err != nil {
		fmt.Println(err)

		return
	}

	idToken2, err := types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        idToken,
		Type:           typ,
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	request := requestbatteryswap.NewRequest(requestbatteryswap.RequestFields{
		RequestId:  requestId,
		IdToken:    idToken2,
		CustomData: nil,
	})

	fmt.Println("requestId:", request.RequestId())
	fmt.Println("idToken:", request.IdToken())
	// Output:
	// requestId: 1
	// idToken: IdTokenType{idToken: 04A1B2C3, type: ISO14443}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := requestbatteryswap.NewResponse(
		requestbatteryswap.ResponseFields{
			Status:     types.GenericStatusEnumTypeAccepted,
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
