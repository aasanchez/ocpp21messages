//go:build !functional && !integration

package notifyreport_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifyreport"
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

	generatedAt, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	seqNo, err := types.NewInteger(seqNoNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := notifyreport.NewRequest(notifyreport.RequestFields{
		RequestId:   requestId,
		GeneratedAt: generatedAt,
		Tbc:         nil,
		SeqNo:       seqNo,
		ReportData:  nil,
		CustomData:  nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestId:", request.RequestId())
	fmt.Println("generatedAt:", request.GeneratedAt())
	fmt.Println("seqNo:", request.SeqNo())
	// Output:
	// requestId: 1
	// generatedAt: 2026-01-02T03:04:05Z
	// seqNo: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := notifyreport.NewResponse(notifyreport.ResponseFields{
		CustomData: nil,
	})

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
