//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/changeavailability"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzChangeAvailabilityRequest fuzzes the rules of operationalStatus in
// changeavailability.NewRequest.
func FuzzChangeAvailabilityRequest(f *testing.F) {
	f.Add(string(types.OperationalStatusEnumTypeInoperative))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			operationalStatus string,
		) {
			fields := sample.ChangeAvailabilityRequest()

			var failing []string

			operationalStatusItem := types.OperationalStatusEnumType(
				operationalStatus,
			)
			operationalStatusBad := !operationalStatusItem.IsValid()
			fields.OperationalStatus = operationalStatusItem
			failing = failIf(failing, "operationalStatus", operationalStatusBad)

			_, err := changeavailability.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzChangeAvailabilityResponse fuzzes the rules of status in
// changeavailability.NewResponse.
func FuzzChangeAvailabilityResponse(f *testing.F) {
	f.Add(string(types.ChangeAvailabilityStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ChangeAvailabilityResponse()

			var failing []string

			statusItem := types.ChangeAvailabilityStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := changeavailability.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
