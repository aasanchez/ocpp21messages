//go:build !functional && !integration

package notifyderalarm_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifyderalarm"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifyderalarm.NewRequest(notifyderalarm.RequestFields{
		ControlType:    types.DERControlEnumTypeEnterService,
		GridEventFault: nil,
		AlarmEnded:     nil,
		Timestamp:      timestamp,
		ExtraInfo:      nil,
		CustomData:     nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("controlType:", request.ControlType())
	fmt.Println("timestamp:", request.Timestamp())
	// Output:
	// controlType: EnterService
	// timestamp: 2026-01-02T03:04:05Z
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := notifyderalarm.NewResponse(notifyderalarm.ResponseFields{
		CustomData: nil,
	})

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
