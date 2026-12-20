//go:build !functional && !integration

package notifycharginglimit_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifycharginglimit"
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

	chargingLimit := types.NewChargingLimitType(types.ChargingLimitTypeFields{
		ChargingLimitSource: chargingLimitSource,
		IsLocalGeneration:   nil,
		IsGridCritical:      nil,
		CustomData:          nil,
	})

	request, err := notifycharginglimit.NewRequest(
		notifycharginglimit.RequestFields{
			EvseId:           nil,
			ChargingLimit:    chargingLimit,
			ChargingSchedule: nil,
			CustomData:       nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("chargingLimit:", request.ChargingLimit())
	// Output:
	// chargingLimit: ChargingLimitType{chargingLimitSource: example}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := notifycharginglimit.NewResponse(
		notifycharginglimit.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
