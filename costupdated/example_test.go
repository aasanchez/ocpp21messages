//go:build !functional && !integration

package costupdated_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/costupdated"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	totalCost, err := types.NewDecimal("1")
	if err != nil {
		fmt.Println(err)

		return
	}

	transactionId, err := types.NewIdentifierString36("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	request := costupdated.NewRequest(costupdated.RequestFields{
		TotalCost:     totalCost,
		TransactionId: transactionId,
		CustomData:    nil,
	})

	fmt.Println("totalCost:", request.TotalCost())
	fmt.Println("transactionId:", request.TransactionId())
	// Output:
	// totalCost: 1
	// transactionId: example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := costupdated.NewResponse(costupdated.ResponseFields{
		CustomData: nil,
	})

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
