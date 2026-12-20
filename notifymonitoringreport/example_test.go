//go:build !functional && !integration

package notifymonitoringreport_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifymonitoringreport"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		requestIdNumber = 1
		seqNoNumber     = 1
	)

	requestId, err := types.NewInteger(requestIdNumber)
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

	request, err := notifymonitoringreport.NewRequest(
		notifymonitoringreport.RequestFields{
			RequestId:   requestId,
			Tbc:         nil,
			SeqNo:       seqNo,
			GeneratedAt: generatedAt,
			Monitor:     nil,
			CustomData:  nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestId:", request.RequestId())
	fmt.Println("seqNo:", request.SeqNo())
	fmt.Println("generatedAt:", request.GeneratedAt())
	// Output:
	// requestId: 1
	// seqNo: 1
	// generatedAt: 2026-01-02T03:04:05Z
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := notifymonitoringreport.NewResponse(
		notifymonitoringreport.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
