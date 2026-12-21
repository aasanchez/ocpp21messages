//go:build !functional && !integration

package getcompositeschedule_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getcompositeschedule"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		durationNumber = 1
		evseIdNumber   = 1
	)

	duration, err := types.NewInteger(durationNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	evseId, err := types.NewInteger(evseIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := getcompositeschedule.NewRequest(
		getcompositeschedule.RequestFields{
			Duration:         duration,
			ChargingRateUnit: nil,
			EvseId:           evseId,
			CustomData:       nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("duration:", request.Duration())
	fmt.Println("evseId:", request.EvseId())
	// Output:
	// duration: 1
	// evseId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types. A response with status Accepted
// also needs schedule.
func ExampleNewResponse() {
	response, err := getcompositeschedule.NewResponse(
		getcompositeschedule.ResponseFields{
			Status:     types.GenericStatusEnumTypeRejected,
			StatusInfo: nil,
			Schedule:   nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Rejected
}
