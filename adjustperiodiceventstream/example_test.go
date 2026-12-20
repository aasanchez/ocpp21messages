//go:build !functional && !integration

package adjustperiodiceventstream_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/adjustperiodiceventstream"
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

	periodicEventStreamParams, err := types.NewPeriodicEventStreamParamsType(
		types.PeriodicEventStreamParamsTypeFields{
			Interval:   nil,
			Values:     nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := adjustperiodiceventstream.NewRequest(
		adjustperiodiceventstream.RequestFields{
			Id:         idValue,
			Params:     periodicEventStreamParams,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("id:", request.Id())
	fmt.Println("params:", request.Params())
	// Output:
	// id: 1
	// params: PeriodicEventStreamParamsType{}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := adjustperiodiceventstream.NewResponse(
		adjustperiodiceventstream.ResponseFields{
			Status:     types.GenericStatusEnumTypeAccepted,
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
