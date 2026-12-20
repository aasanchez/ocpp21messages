//go:build !functional && !integration

package clearedcharginglimit_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/clearedcharginglimit"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	chargingLimitSource, err := types.NewString20("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := clearedcharginglimit.NewRequest(
		clearedcharginglimit.RequestFields{
			ChargingLimitSource: chargingLimitSource,
			EvseId:              nil,
			CustomData:          nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("chargingLimitSource:", request.ChargingLimitSource())
	// Output:
	// chargingLimitSource: example
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := clearedcharginglimit.NewResponse(
		clearedcharginglimit.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
