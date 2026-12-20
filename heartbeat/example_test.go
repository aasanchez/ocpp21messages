//go:build !functional && !integration

package heartbeat_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/heartbeat"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request := heartbeat.NewRequest(heartbeat.RequestFields{
		CustomData: nil,
	})

	fmt.Println("customData:", request.CustomData())
	// Output:
	// customData: <nil>
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	currentTime, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	response := heartbeat.NewResponse(heartbeat.ResponseFields{
		CurrentTime: currentTime,
		CustomData:  nil,
	})

	fmt.Println("currentTime:", response.CurrentTime())
	// Output:
	// currentTime: 2026-01-02T03:04:05Z
}
