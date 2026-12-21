//go:build !functional && !integration

package clearchargingprofile_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/clearchargingprofile"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request := clearchargingprofile.NewRequest(
		clearchargingprofile.RequestFields{
			ChargingProfileId:       nil,
			ChargingProfileCriteria: nil,
			CustomData:              nil,
		},
	)

	fmt.Println("customData:", request.CustomData())
	// Output:
	// customData: <nil>
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.ClearChargingProfileStatusEnumTypeAccepted

	response, err := clearchargingprofile.NewResponse(
		clearchargingprofile.ResponseFields{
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
