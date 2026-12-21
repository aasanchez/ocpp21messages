//go:build !functional && !integration

package getperiodiceventstream_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getperiodiceventstream"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request := getperiodiceventstream.NewRequest(
		getperiodiceventstream.RequestFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", request.CustomData())
	// Output:
	// customData: <nil>
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := getperiodiceventstream.NewResponse(
		getperiodiceventstream.ResponseFields{
			ConstantStreamData: nil,
			CustomData:         nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
