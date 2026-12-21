//go:build !functional && !integration

package updatedynamicschedule_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/updatedynamicschedule"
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

	chargingScheduleUpdate, err := types.NewChargingScheduleUpdateType(
		types.ChargingScheduleUpdateTypeFields{
			Limit:              nil,
			LimitL2:            nil,
			LimitL3:            nil,
			DischargeLimit:     nil,
			DischargeLimitL2:   nil,
			DischargeLimitL3:   nil,
			Setpoint:           nil,
			SetpointL2:         nil,
			SetpointL3:         nil,
			SetpointReactive:   nil,
			SetpointReactiveL2: nil,
			SetpointReactiveL3: nil,
			CustomData:         nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	request := updatedynamicschedule.NewRequest(
		updatedynamicschedule.RequestFields{
			ChargingProfileId: chargingProfileId,
			ScheduleUpdate:    chargingScheduleUpdate,
			CustomData:        nil,
		},
	)

	fmt.Println("chargingProfileId:", request.ChargingProfileId())
	fmt.Println("scheduleUpdate:", request.ScheduleUpdate())
	// Output:
	// chargingProfileId: 1
	// scheduleUpdate: ChargingScheduleUpdateType{}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.ChargingProfileStatusEnumTypeAccepted

	response, err := updatedynamicschedule.NewResponse(
		updatedynamicschedule.ResponseFields{
			Status:     status,
			StatusInfo: nil,
			CustomData: nil,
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
