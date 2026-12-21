//go:build !functional && !integration

package certificatesigned_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/certificatesigned"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	certificateChain, err := types.NewString10000("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := certificatesigned.NewRequest(
		certificatesigned.RequestFields{
			CertificateChain: certificateChain,
			CertificateType:  nil,
			RequestId:        nil,
			CustomData:       nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("certificateChain:", request.CertificateChain())
	// Output:
	// certificateChain: example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.CertificateSignedStatusEnumTypeAccepted

	response, err := certificatesigned.NewResponse(
		certificatesigned.ResponseFields{
			Status:     status,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
