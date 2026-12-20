//go:build !functional && !integration

package gettransactionstatus_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/gettransactionstatus"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request := gettransactionstatus.NewRequest(
		gettransactionstatus.RequestFields{
			TransactionId: nil,
			CustomData:    nil,
		},
	)

	fmt.Println("customData:", request.CustomData())
	// Output:
	// customData: <nil>
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := gettransactionstatus.NewResponse(
		gettransactionstatus.ResponseFields{
			OngoingIndicator: nil,
			MessagesInQueue:  true,
			CustomData:       nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
