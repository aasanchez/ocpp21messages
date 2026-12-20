//go:build !functional && !integration

package publishfirmware_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/publishfirmware"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		requestIdNumber = 1
	)

	location, err := types.NewString2000("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	checksum, err := types.NewIdentifierString32("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	requestId, err := types.NewInteger(requestIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := publishfirmware.NewRequest(publishfirmware.RequestFields{
		Location:      location,
		Retries:       nil,
		Checksum:      checksum,
		RequestId:     requestId,
		RetryInterval: nil,
		CustomData:    nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("location:", request.Location())
	fmt.Println("checksum:", request.Checksum())
	fmt.Println("requestId:", request.RequestId())
	// Output:
	// location: example
	// checksum: example
	// requestId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := publishfirmware.NewResponse(publishfirmware.ResponseFields{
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
