//go:build !functional && !integration

package openperiodiceventstream_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/openperiodiceventstream"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		idNumber                   = 1
		variableMonitoringIdNumber = 1
	)

	idValue, err := types.NewInteger(idNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	variableMonitoringId, err := types.NewInteger(variableMonitoringIdNumber)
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

	constantStreamData, err := types.NewConstantStreamDataType(
		types.ConstantStreamDataTypeFields{
			Id:                   idValue,
			VariableMonitoringId: variableMonitoringId,
			Params:               periodicEventStreamParams,
			CustomData:           nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request := openperiodiceventstream.NewRequest(
		openperiodiceventstream.RequestFields{
			ConstantStreamData: constantStreamData,
			CustomData:         nil,
		},
	)

	fmt.Println("constantStreamData:", request.ConstantStreamData())
	// Output:
	// constantStreamData: ConstantStreamDataType{id: 1, variableMonitoringId: 1, params: PeriodicEventStreamParamsType{}}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := openperiodiceventstream.NewResponse(
		openperiodiceventstream.ResponseFields{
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
