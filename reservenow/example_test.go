//go:build !functional && !integration

package reservenow_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/reservenow"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		idNumber = 1
	)

	idValue, err := types.NewInteger(idNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	expiryDateTime, err := types.NewDateTime("2026-01-02T03:04:05Z")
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

	request, err := reservenow.NewRequest(reservenow.RequestFields{
		Id:             idValue,
		ExpiryDateTime: expiryDateTime,
		ConnectorType:  nil,
		EvseId:         nil,
		IdToken:        idToken2,
		GroupIdToken:   nil,
		CustomData:     nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("id:", request.Id())
	fmt.Println("expiryDateTime:", request.ExpiryDateTime())
	fmt.Println("idToken:", request.IdToken())
	// Output:
	// id: 1
	// expiryDateTime: 2026-01-02T03:04:05Z
	// idToken: IdTokenType{idToken: 04A1B2C3, type: ISO14443}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := reservenow.NewResponse(reservenow.ResponseFields{
		Status:     types.ReserveNowStatusEnumTypeAccepted,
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
