//go:build !functional && !integration

package cleartariffs_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/cleartariffs"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	request, err := cleartariffs.NewRequest(cleartariffs.RequestFields{
		TariffIds:  nil,
		EvseId:     nil,
		CustomData: nil,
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
	clearTariffsResult, err := types.NewClearTariffsResultType(
		types.ClearTariffsResultTypeFields{
			TariffId:   nil,
			Status:     types.TariffClearStatusEnumTypeAccepted,
			StatusInfo: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := cleartariffs.NewResponse(cleartariffs.ResponseFields{
		ClearTariffsResult: []types.ClearTariffsResultType{clearTariffsResult},
		CustomData:         nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
