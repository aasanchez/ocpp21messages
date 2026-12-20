//go:build !functional && !integration

package updatefirmware_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/updatefirmware"
	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRequest builds a request with its required fields. Build each field
// with its constructor in ocpp21types.
func ExampleNewRequest() {
	const (
		requestIdNumber = 1
	)

	requestId, err := types.NewInteger(requestIdNumber)
	if err != nil {
		fmt.Println(err)

		return
	}

	location, err := types.NewString2000("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	retrieveDateTime, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	firmware := types.NewFirmwareType(types.FirmwareTypeFields{
		Location:           location,
		RetrieveDateTime:   retrieveDateTime,
		InstallDateTime:    nil,
		SigningCertificate: nil,
		Signature:          nil,
		CustomData:         nil,
	})

	request, err := updatefirmware.NewRequest(updatefirmware.RequestFields{
		Retries:       nil,
		RetryInterval: nil,
		RequestId:     requestId,
		Firmware:      firmware,
		CustomData:    nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestId:", request.RequestId())
	fmt.Println("firmware:", request.Firmware())
	// Output:
	// requestId: 1
	// firmware: FirmwareType{location: example, retrieveDateTime: 2026-01-02T03:04:05Z}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.UpdateFirmwareStatusEnumTypeAccepted

	response, err := updatefirmware.NewResponse(updatefirmware.ResponseFields{
		Status:     status,
		StatusInfo: nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("status:", response.Status())
	// Output:
	// status: Accepted
}
