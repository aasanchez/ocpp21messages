//go:build !functional && !integration

package logstatusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/logstatusnotification"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request, err := logstatusnotification.NewRequest(
		logstatusnotification.RequestFields{
			Status:     types.UploadLogStatusEnumTypeBadMessage,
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
	// status: BadMessage
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := logstatusnotification.NewResponse(
		logstatusnotification.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
