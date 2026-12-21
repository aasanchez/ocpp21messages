//go:build !functional && !integration

package getreport_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getreport"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		requestIdNumber = 1
	)

	requestId, err := types.NewInteger(requestIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := getreport.NewRequest(getreport.RequestFields{
		RequestId:         requestId,
		ComponentCriteria: nil,
		ComponentVariable: nil,
		CustomData:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestId:", request.RequestId())
	// Output:
	// requestId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.GenericDeviceModelStatusEnumTypeAccepted

	response, err := getreport.NewResponse(getreport.ResponseFields{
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
