//go:build !functional && !integration

package cancelreservation_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/cancelreservation"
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

	request, err := cancelreservation.NewRequest(
		cancelreservation.RequestFields{
			ReservationId: reservationId,
			CustomData:    nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("reservationId:", request.ReservationId())
	// Output:
	// reservationId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.CancelReservationStatusEnumTypeAccepted

	response, err := cancelreservation.NewResponse(
		cancelreservation.ResponseFields{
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
