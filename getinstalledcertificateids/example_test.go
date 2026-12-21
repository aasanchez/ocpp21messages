//go:build !functional && !integration

package getinstalledcertificateids_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getinstalledcertificateids"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request, err := getinstalledcertificateids.NewRequest(
		getinstalledcertificateids.RequestFields{
			CertificateType: nil,
			CustomData:      nil,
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
	status := types.GetInstalledCertificateStatusEnumTypeAccepted

	response, err := getinstalledcertificateids.NewResponse(
		getinstalledcertificateids.ResponseFields{
			Status:                   status,
			CertificateHashDataChain: nil,
			StatusInfo:               nil,
			CustomData:               nil,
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
