//go:build !functional && !integration

package getlog_test

import (
	"fmt"

	"github.com/evcorehq/ocpp21messages/getlog"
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

	remoteLocation, err := types.NewString2000("example")
	if err != nil {
		fmt.Println(err)

		return
	}

	logParameters := types.NewLogParametersType(types.LogParametersTypeFields{
		RemoteLocation:  remoteLocation,
		OldestTimestamp: nil,
		LatestTimestamp: nil,
		CustomData:      nil,
	})

	request, err := getlog.NewRequest(getlog.RequestFields{
		LogType:       types.LogEnumTypeDiagnosticsLog,
		RequestId:     requestId,
		Retries:       nil,
		RetryInterval: nil,
		Log:           logParameters,
		CustomData:    nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println("logType:", request.LogType())
	fmt.Println("requestId:", request.RequestId())
	fmt.Println("log:", request.Log())
	// Output:
	// logType: DiagnosticsLog
	// requestId: 1
	// log: LogParametersType{remoteLocation: example}
}

// ExampleNewResponse builds a response with its required fields. Build each
// field with its constructor in ocpp21types.
func ExampleNewResponse() {
	response, err := getlog.NewResponse(getlog.ResponseFields{
		Status:     types.LogStatusEnumTypeAccepted,
		Filename:   nil,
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
