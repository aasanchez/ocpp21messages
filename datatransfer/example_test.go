//go:build !functional && !integration

package datatransfer_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/datatransfer"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	vendorId, err := types.NewString255("com.example")
	if err != nil {
		fmt.Println(err)

		return
	}

	request := datatransfer.NewRequest(datatransfer.RequestFields{
		MessageId:  nil,
		Data:       nil,
		VendorId:   vendorId,
		CustomData: nil,
	})

	fmt.Println("vendorId:", request.VendorId())
	// Output:
	// vendorId: com.example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := datatransfer.NewResponse(datatransfer.ResponseFields{
		Status:     types.DataTransferStatusEnumTypeAccepted,
		Data:       nil,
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
