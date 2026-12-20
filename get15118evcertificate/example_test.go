//go:build !functional && !integration

package get15118evcertificate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/get15118evcertificate"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	iso15118SchemaVersion, err := types.NewString50("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	exiRequest, err := types.NewString11000("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	action := types.CertificateActionEnumTypeInstall

	request, err := get15118evcertificate.NewRequest(
		get15118evcertificate.RequestFields{
			Iso15118SchemaVersion:            iso15118SchemaVersion,
			Action:                           action,
			ExiRequest:                       exiRequest,
			MaximumContractCertificateChains: nil,
			PrioritizedEMAIDs:                nil,
			CustomData:                       nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("iso15118SchemaVersion:", request.Iso15118SchemaVersion())
	fmt.Println("action:", request.Action())
	fmt.Println("exiRequest:", request.ExiRequest())
	// Output:
	// iso15118SchemaVersion: example
	// action: Install
	// exiRequest: example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.Iso15118EVCertificateStatusEnumTypeAccepted

	exiResponse, err := types.NewString17000("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := get15118evcertificate.NewResponse(
		get15118evcertificate.ResponseFields{
			Status:             status,
			ExiResponse:        exiResponse,
			RemainingContracts: nil,
			StatusInfo:         nil,
			CustomData:         nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	fmt.Println("exiResponse:", response.ExiResponse())
	// Output:
	// status: Accepted
	// exiResponse: example
}
