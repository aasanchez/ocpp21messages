//go:build !functional && !integration

package reset_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/reset"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request, err := reset.NewRequest(reset.RequestFields{
		Type:       types.ResetEnumTypeImmediate,
		EvseId:     nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("type:", request.Type())
	// Output:
	// type: Immediate
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := reset.NewResponse(reset.ResponseFields{
		Status:     types.ResetStatusEnumTypeAccepted,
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
