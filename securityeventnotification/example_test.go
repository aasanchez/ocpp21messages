//go:build !functional && !integration

package securityeventnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/securityeventnotification"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	typ, err := types.NewString50("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	request := securityeventnotification.NewRequest(
		securityeventnotification.RequestFields{
			Type:       typ,
			Timestamp:  timestamp,
			TechInfo:   nil,
			CustomData: nil,
		},
	)

	fmt.Println("type:", request.Type())
	fmt.Println("timestamp:", request.Timestamp())
	// Output:
	// type: example
	// timestamp: 2026-01-02T03:04:05Z
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := securityeventnotification.NewResponse(
		securityeventnotification.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
