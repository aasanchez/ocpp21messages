//go:build !functional && !integration

package getvariables_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getvariables"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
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

	getVariableData, err := types.NewGetVariableDataType(
		types.GetVariableDataTypeFields{
			AttributeType: nil,
			Component:     component,
			Variable:      variable,
			CustomData:    nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := getvariables.NewRequest(getvariables.RequestFields{
		GetVariableData: []types.GetVariableDataType{getVariableData},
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

	getVariableResult, err := types.NewGetVariableResultType(
		types.GetVariableResultTypeFields{
			AttributeStatus:     types.GetVariableStatusEnumTypeAccepted,
			AttributeType:       nil,
			AttributeValue:      &attributeValue,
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

	response, err := getvariables.NewResponse(getvariables.ResponseFields{
		GetVariableResult: []types.GetVariableResultType{getVariableResult},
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
