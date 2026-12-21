//go:build !functional && !integration

package bootnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/bootnotification"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	model, err := types.NewString20("SingleSocketCharger")
	if err != nil {
		fmt.Println(err)

		return
	}

	vendorName, err := types.NewString50("VendorX")
	if err != nil {
		fmt.Println(err)

		return
	}

	chargingStation := types.NewChargingStationType(
		types.ChargingStationTypeFields{
			SerialNumber:    nil,
			Model:           model,
			VendorName:      vendorName,
			FirmwareVersion: nil,
			Modem:           nil,
			CustomData:      nil,
		},
	)

	request, err := bootnotification.NewRequest(bootnotification.RequestFields{
		Reason:          types.BootReasonEnumTypeApplicationReset,
		ChargingStation: chargingStation,
		CustomData:      nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("reason:", request.Reason())
	fmt.Println("chargingStation:", request.ChargingStation())
	// Output:
	// reason: ApplicationReset
	// chargingStation: ChargingStationType{model: SingleSocketCharger, vendorName: VendorX}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	const (
		intervalNumber = 1
	)

	currentTime, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	interval, err := types.NewInteger(intervalNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := bootnotification.NewResponse(
		bootnotification.ResponseFields{
			CurrentTime: currentTime,
			Interval:    interval,
			Status:      types.RegistrationStatusEnumTypeAccepted,
			StatusInfo:  nil,
			CustomData:  nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("currentTime:", response.CurrentTime())
	fmt.Println("interval:", response.Interval())
	fmt.Println("status:", response.Status())
	// Output:
	// currentTime: 2026-01-02T03:04:05Z
	// interval: 1
	// status: Accepted
}
