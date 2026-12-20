//go:build !functional && !integration

package batteryswap_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/batteryswap"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		requestIdNumber = 1
		evseIdNumber    = 1
	)

	requestId, err := types.NewInteger(requestIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	idToken, err := types.NewIdentifierString255("04A1B2C3")
	if err != nil {
		fmt.Println(err)

		return
	}

	typ, err := types.NewString20("ISO14443")
	if err != nil {
		fmt.Println(err)

		return
	}

	idToken2, err := types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        idToken,
		Type:           typ,
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	evseId, err := types.NewInteger(evseIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	serialNumber, err := types.NewString50("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	soC, err := types.NewDecimal("1")
	if err != nil {
		fmt.Println(err)

		return
	}

	soH, err := types.NewDecimal("1")
	if err != nil {
		fmt.Println(err)

		return
	}

	batteryData, err := types.NewBatteryDataType(types.BatteryDataTypeFields{
		EvseId:         evseId,
		SerialNumber:   serialNumber,
		SoC:            soC,
		SoH:            soH,
		ProductionDate: nil,
		VendorInfo:     nil,
		CustomData:     nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := batteryswap.NewRequest(batteryswap.RequestFields{
		EventType:   types.BatterySwapEventEnumTypeBatteryIn,
		RequestId:   requestId,
		IdToken:     idToken2,
		BatteryData: []types.BatteryDataType{batteryData},
		CustomData:  nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("eventType:", request.EventType())
	fmt.Println("requestId:", request.RequestId())
	fmt.Println("idToken:", request.IdToken())
	// Output:
	// eventType: BatteryIn
	// requestId: 1
	// idToken: IdTokenType{idToken: 04A1B2C3, type: ISO14443}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := batteryswap.NewResponse(batteryswap.ResponseFields{
		CustomData: nil,
	})

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
