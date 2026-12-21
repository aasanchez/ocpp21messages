//go:build !functional && !integration

package getcertificatestatus_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getcertificatestatus"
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

	responderURL, err := types.NewString2000("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	oCSPRequestData, err := types.NewOCSPRequestDataType(
		types.OCSPRequestDataTypeFields{
			HashAlgorithm:  types.HashAlgorithmEnumTypeSHA256,
			IssuerNameHash: issuerNameHash,
			IssuerKeyHash:  issuerKeyHash,
			SerialNumber:   serialNumber,
			ResponderURL:   responderURL,
			CustomData:     nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := getcertificatestatus.NewRequest(
		getcertificatestatus.RequestFields{
			OcspRequestData: oCSPRequestData,
			CustomData:      nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("ocspRequestData:", request.OcspRequestData())
	// Output:
	// ocspRequestData: OCSPRequestDataType{hashAlgorithm: SHA256, issuerNameHash: example, issuerKeyHash: example, serialNumber: example, responderURL: example}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types. A response with status Accepted
// also needs ocspResult.
func ExampleNewResponse() {
	status := types.GetCertificateStatusEnumTypeFailed

	response, err := getcertificatestatus.NewResponse(
		getcertificatestatus.ResponseFields{
			Status:     status,
			OcspResult: nil,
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
	// status: Failed
}
