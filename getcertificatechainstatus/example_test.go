//go:build !functional && !integration

package getcertificatechainstatus_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getcertificatechainstatus"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	urls, err := types.NewString2000("example")
	if err != nil {
		fmt.Println(err)

		return
	}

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

	statusRequestInfo, err := types.NewCertificateStatusRequestInfoType(
		types.CertificateStatusRequestInfoTypeFields{
			Source:              types.CertificateStatusSourceEnumTypeCRL,
			Urls:                []types.String2000{urls},
			CertificateHashData: certificateHashData,
			CustomData:          nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := getcertificatechainstatus.NewRequest(
		getcertificatechainstatus.RequestFields{
			CertificateStatusRequests: []types.CertificateStatusRequestInfoType{
				statusRequestInfo,
			},
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("customData:", request.CustomData())
	// Output:
	// customData: <nil>
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	nextUpdate, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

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

	certificateStatus, err := types.NewCertificateStatusType(
		types.CertificateStatusTypeFields{
			Source:              types.CertificateStatusSourceEnumTypeCRL,
			Status:              types.CertificateStatusEnumTypeGood,
			NextUpdate:          nextUpdate,
			CertificateHashData: certificateHashData,
			CustomData:          nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := getcertificatechainstatus.NewResponse(
		getcertificatechainstatus.ResponseFields{
			CertificateStatus: []types.CertificateStatusType{certificateStatus},
			CustomData:        nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
