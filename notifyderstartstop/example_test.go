//go:build !functional && !integration

package notifyderstartstop_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifyderstartstop"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	controlId, err := types.NewIdentifierString36("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifyderstartstop.NewRequest(
		notifyderstartstop.RequestFields{
			ControlId:     controlId,
			Started:       true,
			Timestamp:     timestamp,
			SupersededIds: nil,
			CustomData:    nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("controlId:", request.ControlId())
	fmt.Println("timestamp:", request.Timestamp())
	// Output:
	// controlId: example
	// timestamp: 2026-01-02T03:04:05Z
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := notifyderstartstop.NewResponse(
		notifyderstartstop.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
