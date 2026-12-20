//go:build !functional && !integration

package notifyprioritycharging_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifyprioritycharging"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	transactionId, err := types.NewIdentifierString36("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	request := notifyprioritycharging.NewRequest(
		notifyprioritycharging.RequestFields{
			TransactionId: transactionId,
			Activated:     true,
			CustomData:    nil,
		},
	)

	fmt.Println("transactionId:", request.TransactionId())
	// Output:
	// transactionId: example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := notifyprioritycharging.NewResponse(
		notifyprioritycharging.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
