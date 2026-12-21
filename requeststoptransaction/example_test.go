//go:build !functional && !integration

package requeststoptransaction_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/requeststoptransaction"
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

	request := requeststoptransaction.NewRequest(
		requeststoptransaction.RequestFields{
			TransactionId: transactionId,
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
	status := types.RequestStartStopStatusEnumTypeAccepted

	response, err := requeststoptransaction.NewResponse(
		requeststoptransaction.ResponseFields{
			Status:     status,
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
