//go:build !functional && !integration

package cleardercontrol_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/cleardercontrol"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request, err := cleardercontrol.NewRequest(cleardercontrol.RequestFields{
		IsDefault:   true,
		ControlType: nil,
		ControlId:   nil,
		CustomData:  nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("customData:", request.CustomData())
	// Output:
	// customData: <nil>
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := cleardercontrol.NewResponse(cleardercontrol.ResponseFields{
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
