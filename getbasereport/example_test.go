//go:build !functional && !integration

package getbasereport_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getbasereport"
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

	reportBase := types.ReportBaseEnumTypeConfigurationInventory

	request, err := getbasereport.NewRequest(getbasereport.RequestFields{
		RequestId:  requestId,
		ReportBase: reportBase,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("requestId:", request.RequestId())
	fmt.Println("reportBase:", request.ReportBase())
	// Output:
	// requestId: 1
	// reportBase: ConfigurationInventory
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	status := types.GenericDeviceModelStatusEnumTypeAccepted

	response, err := getbasereport.NewResponse(getbasereport.ResponseFields{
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
