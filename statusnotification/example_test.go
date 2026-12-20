//go:build !functional && !integration

package statusnotification_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/statusnotification"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		evseIdNumber      = 1
		connectorIdNumber = 1
	)

	timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	evseId, err := types.NewInteger(evseIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	connectorId, err := types.NewInteger(connectorIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	request, err := statusnotification.NewRequest(
		statusnotification.RequestFields{
			Timestamp:       timestamp,
			ConnectorStatus: types.ConnectorStatusEnumTypeAvailable,
			EvseId:          evseId,
			ConnectorId:     connectorId,
			CustomData:      nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("timestamp:", request.Timestamp())
	fmt.Println("connectorStatus:", request.ConnectorStatus())
	fmt.Println("evseId:", request.EvseId())
	fmt.Println("connectorId:", request.ConnectorId())
	// Output:
	// timestamp: 2026-01-02T03:04:05Z
	// connectorStatus: Available
	// evseId: 1
	// connectorId: 1
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response := statusnotification.NewResponse(
		statusnotification.ResponseFields{
			CustomData: nil,
		},
	)

	fmt.Println("customData:", response.CustomData())
	// Output:
	// customData: <nil>
}
