//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/publishfirmware"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzPublishFirmwareRequest fuzzes the rules of retries, requestId and
// retryInterval in publishfirmware.NewRequest.
func FuzzPublishFirmwareRequest(f *testing.F) {
	const (
		retriesMin            = 0
		retriesBelowMin       = -1
		requestIdMin          = 0
		requestIdBelowMin     = -1
		retryIntervalMin      = 0
		retryIntervalBelowMin = -1
	)

	f.Add(retriesMin, requestIdMin, retryIntervalMin)
	f.Add(retriesBelowMin, requestIdBelowMin, retryIntervalBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			retries int,
			requestId int,
			retryInterval int,
		) {
			fields := sample.PublishFirmwareRequest()

			var failing []string

			retriesItem := integerOrSkip(t, retries)
			retriesBad := retries < retriesMin
			fields.Retries = &retriesItem
			failing = failIf(failing, "retries", retriesBad)
			requestIdItem := integerOrSkip(t, requestId)
			requestIdBad := requestId < requestIdMin
			fields.RequestId = requestIdItem
			failing = failIf(failing, "requestId", requestIdBad)
			retryIntervalItem := integerOrSkip(t, retryInterval)
			retryIntervalBad := retryInterval < retryIntervalMin
			fields.RetryInterval = &retryIntervalItem
			failing = failIf(failing, "retryInterval", retryIntervalBad)

			_, err := publishfirmware.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzPublishFirmwareResponse fuzzes the rules of status in
// publishfirmware.NewResponse.
func FuzzPublishFirmwareResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.PublishFirmwareResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := publishfirmware.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
