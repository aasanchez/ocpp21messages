//go:build !functional && !integration

package pulldynamicscheduleupdate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		chargingProfileIdNumber = 1
	)

	chargingProfileId, err := types.NewInteger(chargingProfileIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request := pulldynamicscheduleupdate.NewRequest(
		pulldynamicscheduleupdate.RequestFields{
			ChargingProfileId: chargingProfileId,
			CustomData:        nil,
		},
	)

	fmt.Println("chargingProfileId:", request.ChargingProfileId())
	// Output:
	// chargingProfileId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.ChargingProfileStatusEnumTypeAccepted

	response, err := pulldynamicscheduleupdate.NewResponse(
		pulldynamicscheduleupdate.ResponseFields{
			Status:         status,
			ScheduleUpdate: nil,
			StatusInfo:     nil,
			CustomData:     nil,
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
