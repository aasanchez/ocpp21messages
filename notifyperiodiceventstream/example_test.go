//go:build !functional && !integration

package notifyperiodiceventstream_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/notifyperiodiceventstream"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		idNumber      = 1
		pendingNumber = 1
	)

	idValue, err := types.NewInteger(idNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	pending, err := types.NewInteger(pendingNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	basetime, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	tValue, err := types.NewDecimal("1")
	if err != nil {
		fmt.Println(err)

		return
	}

	vValue, err := types.NewString2500("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	streamDataElement := types.NewStreamDataElementType(
		types.StreamDataElementTypeFields{
			T:          tValue,
			V:          vValue,
			CustomData: nil,
		},
	)

	request, err := notifyperiodiceventstream.NewRequest(
		notifyperiodiceventstream.RequestFields{
			Id:         idValue,
			Pending:    pending,
			Basetime:   basetime,
			Data:       []types.StreamDataElementType{streamDataElement},
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("id:", request.Id())
	fmt.Println("pending:", request.Pending())
	fmt.Println("basetime:", request.Basetime())
	// Output:
	// id: 1
	// pending: 1
	// basetime: 2026-01-02T03:04:05Z
}
