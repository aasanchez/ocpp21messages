//go:build !functional && !integration

package deletecertificate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/deletecertificate"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	issuerNameHash, err := types.NewIdentifierString128("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	issuerKeyHash, err := types.NewString128("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	serialNumber, err := types.NewIdentifierString40("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	certificateHashData, err := types.NewCertificateHashDataType(
		types.CertificateHashDataTypeFields{
			HashAlgorithm:  types.HashAlgorithmEnumTypeSHA256,
			IssuerNameHash: issuerNameHash,
			IssuerKeyHash:  issuerKeyHash,
			SerialNumber:   serialNumber,
			CustomData:     nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := deletecertificate.NewRequest(
		deletecertificate.RequestFields{
			CertificateHashData: certificateHashData,
			CustomData:          nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("certificateHashData:", request.CertificateHashData())
	// Output:
	// certificateHashData: CertificateHashDataType{hashAlgorithm: SHA256, issuerNameHash: example, issuerKeyHash: example, serialNumber: example}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.DeleteCertificateStatusEnumTypeAccepted

	response, err := deletecertificate.NewResponse(
		deletecertificate.ResponseFields{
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
