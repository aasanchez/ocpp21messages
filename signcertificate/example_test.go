//go:build !functional && !integration

package signcertificate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/signcertificate"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	csr, err := types.NewString5500("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := signcertificate.NewRequest(signcertificate.RequestFields{
		Csr:                 csr,
		CertificateType:     nil,
		RequestId:           nil,
		HashRootCertificate: nil,
		CustomData:          nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("csr:", request.Csr())
	// Output:
	// csr: example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := signcertificate.NewResponse(signcertificate.ResponseFields{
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
