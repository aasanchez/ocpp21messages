//go:build !functional && !integration

package setdercontrol_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/setdercontrol"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	controlId, err := types.NewIdentifierString36("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := setdercontrol.NewRequest(setdercontrol.RequestFields{
		IsDefault:         true,
		ControlId:         controlId,
		ControlType:       types.DERControlEnumTypeEnterService,
		Curve:             nil,
		FixedPFAbsorb:     nil,
		FixedPFInject:     nil,
		FixedVar:          nil,
		LimitMaxDischarge: nil,
		FreqDroop:         nil,
		EnterService:      nil,
		Gradient:          nil,
		CustomData:        nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("controlId:", request.ControlId())
	fmt.Println("controlType:", request.ControlType())
	// Output:
	// controlId: example
	// controlType: EnterService
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := setdercontrol.NewResponse(setdercontrol.ResponseFields{
		Status:        types.DERControlStatusEnumTypeAccepted,
		SupersededIds: nil,
		StatusInfo:    nil,
		CustomData:    nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
