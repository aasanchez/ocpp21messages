//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/bootnotification"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzBootNotificationRequest fuzzes the rules of reason in
// bootnotification.NewRequest.
func FuzzBootNotificationRequest(f *testing.F) {
	f.Add(string(types.BootReasonEnumTypeApplicationReset))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			reason string,
		) {
			fields := sample.BootNotificationRequest()

			var failing []string

			reasonItem := types.BootReasonEnumType(reason)
			reasonBad := !reasonItem.IsValid()
			fields.Reason = reasonItem
			failing = failIf(failing, "reason", reasonBad)

			_, err := bootnotification.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzBootNotificationResponse fuzzes the rules of status in
// bootnotification.NewResponse.
func FuzzBootNotificationResponse(f *testing.F) {
	f.Add(string(types.RegistrationStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.BootNotificationResponse()

			var failing []string

			statusItem := types.RegistrationStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := bootnotification.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
