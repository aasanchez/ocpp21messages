//go:build !functional && !integration

package closeperiodiceventstream_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/closeperiodiceventstream"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		idNumber = 1
	)

	idValue, err := types.NewInteger(idNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := closeperiodiceventstream.NewRequest(
		closeperiodiceventstream.RequestFields{
			Id:         idValue,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("id:", request.Id())
	// Output:
	// id: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := closeperiodiceventstream.NewResponse(
		closeperiodiceventstream.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
