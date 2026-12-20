//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/customerinformation"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzCustomerInformationRequest fuzzes the rules of requestId in
// customerinformation.NewRequest.
func FuzzCustomerInformationRequest(f *testing.F) {
	const (
		requestIdMin      = 0
		requestIdBelowMin = -1
	)

	f.Add(requestIdMin)
	f.Add(requestIdBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			requestId int,
		) {
			fields := sample.CustomerInformationRequest()

			var failing []string

			requestIdItem := integerOrSkip(t, requestId)
			requestIdBad := requestId < requestIdMin
			fields.RequestId = requestIdItem
			failing = failIf(failing, "requestId", requestIdBad)

			_, err := customerinformation.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzCustomerInformationResponse fuzzes the rules of status in
// customerinformation.NewResponse.
func FuzzCustomerInformationResponse(f *testing.F) {
	f.Add(string(types.CustomerInformationStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.CustomerInformationResponse()

			var failing []string

			statusItem := types.CustomerInformationStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := customerinformation.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
