//go:build !functional && !integration

package notifydisplaymessages_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifydisplaymessages"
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

	request, err := notifydisplaymessages.NewRequest(
		notifydisplaymessages.RequestFields{
			RequestId:   requestId,
			Tbc:         nil,
			MessageInfo: nil,
			CustomData:  nil,
		},
	)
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
	response := notifydisplaymessages.NewResponse(
		notifydisplaymessages.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
