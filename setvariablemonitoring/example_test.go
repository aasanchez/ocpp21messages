//go:build !functional && !integration

package setvariablemonitoring_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/setvariablemonitoring"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		severityNumber = 1
	)

	value, err := types.NewDecimal("1")
	if err != nil {
		fmt.Println(err)

		return
	}

	severity, err := types.NewInteger(severityNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	name, err := types.NewIdentifierString50("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	component, err := types.NewComponentType(types.ComponentTypeFields{
		Name:       name,
		Instance:   nil,
		Evse:       nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	name2, err := types.NewIdentifierString50("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	variable := types.NewVariableType(types.VariableTypeFields{
		Name:       name2,
		Instance:   nil,
		CustomData: nil,
	})

	setMonitoringData, err := types.NewSetMonitoringDataType(
		types.SetMonitoringDataTypeFields{
			Id:                  nil,
			Transaction:         nil,
			Value:               value,
			Type:                types.MonitorEnumTypeUpperThreshold,
			Severity:            severity,
			Component:           component,
			Variable:            variable,
			PeriodicEventStream: nil,
			CustomData:          nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := setvariablemonitoring.NewRequest(
		setvariablemonitoring.RequestFields{
			SetMonitoringData: []types.SetMonitoringDataType{setMonitoringData},
			CustomData:        nil,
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
		severityNumber = 1
	)

	status := types.SetMonitoringStatusEnumTypeAccepted

	severity, err := types.NewInteger(severityNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	name, err := types.NewIdentifierString50("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	component, err := types.NewComponentType(types.ComponentTypeFields{
		Name:       name,
		Instance:   nil,
		Evse:       nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	name2, err := types.NewIdentifierString50("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	variable := types.NewVariableType(types.VariableTypeFields{
		Name:       name2,
		Instance:   nil,
		CustomData: nil,
	})

	setMonitoringResult, err := types.NewSetMonitoringResultType(
		types.SetMonitoringResultTypeFields{
			Id:         nil,
			Status:     status,
			Type:       types.MonitorEnumTypeUpperThreshold,
			Severity:   severity,
			Component:  component,
			Variable:   variable,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := setvariablemonitoring.NewResponse(
		setvariablemonitoring.ResponseFields{
			SetMonitoringResult: []types.SetMonitoringResultType{
				setMonitoringResult,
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
