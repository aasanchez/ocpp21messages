//go:build !functional && !integration

package requeststarttransaction_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/requeststarttransaction"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		remoteStartIdNumber = 1
	)

	remoteStartId, err := types.NewInteger(remoteStartIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	idToken, err := types.NewIdentifierString255("04A1B2C3")
	if err != nil {
		fmt.Println(err)

		return
	}

	typ, err := types.NewString20("ISO14443")
	if err != nil {
		fmt.Println(err)

		return
	}

	idToken2, err := types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        idToken,
		Type:           typ,
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := requeststarttransaction.NewRequest(
		requeststarttransaction.RequestFields{
			EvseId:          nil,
			RemoteStartId:   remoteStartId,
			IdToken:         idToken2,
			ChargingProfile: nil,
			GroupIdToken:    nil,
			CustomData:      nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("remoteStartId:", request.RemoteStartId())
	fmt.Println("idToken:", request.IdToken())
	// Output:
	// remoteStartId: 1
	// idToken: IdTokenType{idToken: 04A1B2C3, type: ISO14443}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.RequestStartStopStatusEnumTypeAccepted

	response, err := requeststarttransaction.NewResponse(
		requeststarttransaction.ResponseFields{
			Status:        status,
			TransactionId: nil,
			StatusInfo:    nil,
			CustomData:    nil,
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
