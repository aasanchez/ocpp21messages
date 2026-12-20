//go:build !functional && !integration

package changeavailability_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/changeavailability"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	operationalStatus := types.OperationalStatusEnumTypeInoperative

	request, err := changeavailability.NewRequest(
		changeavailability.RequestFields{
			OperationalStatus: operationalStatus,
			Evse:              nil,
			CustomData:        nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("operationalStatus:", request.OperationalStatus())
	// Output:
	// operationalStatus: Inoperative
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.ChangeAvailabilityStatusEnumTypeAccepted

	response, err := changeavailability.NewResponse(
		changeavailability.ResponseFields{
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
