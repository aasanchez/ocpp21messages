//go:build !functional && !integration

package getdercontrol_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getdercontrol"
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

	request, err := getdercontrol.NewRequest(getdercontrol.RequestFields{
		RequestId:   requestId,
		IsDefault:   nil,
		ControlType: nil,
		ControlId:   nil,
		CustomData:  nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestId:", request.RequestId())
	// Output:
	// requestId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := getdercontrol.NewResponse(getdercontrol.ResponseFields{
		Status:     types.DERControlStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
