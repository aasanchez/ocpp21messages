//go:build !functional && !integration

package afrrsignal_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/afrrsignal"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		signalNumber = 1
	)

	timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	signal, err := types.NewInteger(signalNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request := afrrsignal.NewRequest(afrrsignal.RequestFields{
		Timestamp:  timestamp,
		Signal:     signal,
		CustomData: nil,
	})

	fmt.Println("timestamp:", request.Timestamp())
	fmt.Println("signal:", request.Signal())
	// Output:
	// timestamp: 2026-01-02T03:04:05Z
	// signal: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := afrrsignal.NewResponse(afrrsignal.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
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
