//go:build !functional && !integration

package clearvariablemonitoring_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/clearvariablemonitoring"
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

	request, err := clearvariablemonitoring.NewRequest(
		clearvariablemonitoring.RequestFields{
			Id:         []types.Integer{idValue},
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
	const (
		idNumber = 1
	)

	status := types.ClearMonitoringStatusEnumTypeAccepted

	idValue, err := types.NewInteger(idNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	clearMonitoringResult, err := types.NewClearMonitoringResultType(
		types.ClearMonitoringResultTypeFields{
			Status:     status,
			Id:         idValue,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := clearvariablemonitoring.NewResponse(
		clearvariablemonitoring.ResponseFields{
			ClearMonitoringResult: []types.ClearMonitoringResultType{
				clearMonitoringResult,
			},
			CustomData: nil,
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
