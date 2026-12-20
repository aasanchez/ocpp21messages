//go:build !functional && !integration

package publishfirmwarestatusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request, err := publishfirmwarestatusnotification.NewRequest(
		publishfirmwarestatusnotification.RequestFields{
			Status:     types.PublishFirmwareStatusEnumTypeIdle,
			Location:   nil,
			RequestId:  nil,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", request.Status())
	// Output:
	// status: Idle
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := publishfirmwarestatusnotification.NewResponse(
		publishfirmwarestatusnotification.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
