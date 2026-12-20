//go:build !functional && !integration

package reservationstatusupdate_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/reservationstatusupdate"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		reservationIdNumber = 1
	)

	reservationId, err := types.NewInteger(reservationIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	reservationUpdateStatus := types.ReservationUpdateStatusEnumTypeExpired

	request, err := reservationstatusupdate.NewRequest(
		reservationstatusupdate.RequestFields{
			ReservationId:           reservationId,
			ReservationUpdateStatus: reservationUpdateStatus,
			CustomData:              nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("reservationId:", request.ReservationId())
	fmt.Println("reservationUpdateStatus:", request.ReservationUpdateStatus())
	// Output:
	// reservationId: 1
	// reservationUpdateStatus: Expired
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := reservationstatusupdate.NewResponse(
		reservationstatusupdate.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
