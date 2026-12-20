//go:build !functional && !integration

package notifycustomerinformation_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifycustomerinformation"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		seqNoNumber     = 1
		requestIdNumber = 1
	)

	data, err := types.NewString512("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	seqNo, err := types.NewInteger(seqNoNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	generatedAt, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	requestId, err := types.NewInteger(requestIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifycustomerinformation.NewRequest(
		notifycustomerinformation.RequestFields{
			Data:        data,
			Tbc:         nil,
			SeqNo:       seqNo,
			GeneratedAt: generatedAt,
			RequestId:   requestId,
			CustomData:  nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("data:", request.Data())
	fmt.Println("seqNo:", request.SeqNo())
	fmt.Println("generatedAt:", request.GeneratedAt())
	fmt.Println("requestId:", request.RequestId())
	// Output:
	// data: example
	// seqNo: 1
	// generatedAt: 2026-01-02T03:04:05Z
	// requestId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := notifycustomerinformation.NewResponse(
		notifycustomerinformation.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
