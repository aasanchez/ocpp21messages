//go:build !functional && !integration

package triggermessage_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/triggermessage"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	requestedMessage := types.MessageTriggerEnumTypeBootNotification

	request, err := triggermessage.NewRequest(triggermessage.RequestFields{
		RequestedMessage: requestedMessage,
		CustomTrigger:    nil,
		Evse:             nil,
		CustomData:       nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestedMessage:", request.RequestedMessage())
	// Output:
	// requestedMessage: BootNotification
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.TriggerMessageStatusEnumTypeAccepted

	response, err := triggermessage.NewResponse(triggermessage.ResponseFields{
		Status:     status,
		StatusInfo: nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
