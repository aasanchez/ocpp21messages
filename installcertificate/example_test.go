//go:build !functional && !integration

package installcertificate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/installcertificate"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	certificateType := types.InstallCertificateUseEnumTypeV2GRootCertificate

	certificate, err := types.NewString10000("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := installcertificate.NewRequest(
		installcertificate.RequestFields{
			CertificateType: certificateType,
			Certificate:     certificate,
			CustomData:      nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("certificateType:", request.CertificateType())
	fmt.Println("certificate:", request.Certificate())
	// Output:
	// certificateType: V2GRootCertificate
	// certificate: example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.InstallCertificateStatusEnumTypeAccepted

	response, err := installcertificate.NewResponse(
		installcertificate.ResponseFields{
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
