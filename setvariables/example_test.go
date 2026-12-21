//go:build !functional && !integration

package setvariables_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/setvariables"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	attributeValue, err := types.NewString2500("example")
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

	setVariableData, err := types.NewSetVariableDataType(
		types.SetVariableDataTypeFields{
			AttributeType:  nil,
			AttributeValue: attributeValue,
			Component:      component,
			Variable:       variable,
			CustomData:     nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := setvariables.NewRequest(setvariables.RequestFields{
		SetVariableData: []types.SetVariableDataType{setVariableData},
		CustomData:      nil,
	})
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

	setVariableResult, err := types.NewSetVariableResultType(
		types.SetVariableResultTypeFields{
			AttributeType:       nil,
			AttributeStatus:     types.SetVariableStatusEnumTypeAccepted,
			Component:           component,
			Variable:            variable,
			AttributeStatusInfo: nil,
			CustomData:          nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := setvariables.NewResponse(setvariables.ResponseFields{
		SetVariableResult: []types.SetVariableResultType{setVariableResult},
		CustomData:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
