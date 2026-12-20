//go:build !functional && !integration

package notifywebpaymentstarted_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifywebpaymentstarted"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		evseIdNumber  = 1
		timeoutNumber = 1
	)

	evseId, err := types.NewInteger(evseIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	timeout, err := types.NewInteger(timeoutNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifywebpaymentstarted.NewRequest(
		notifywebpaymentstarted.RequestFields{
			EvseId:     evseId,
			Timeout:    timeout,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("evseId:", request.EvseId())
	fmt.Println("timeout:", request.Timeout())
	// Output:
	// evseId: 1
	// timeout: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := notifywebpaymentstarted.NewResponse(
		notifywebpaymentstarted.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
