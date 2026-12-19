//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/logstatusnotification"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzLogStatusNotificationRequest fuzzes the rules of status in
// logstatusnotification.NewRequest.
func FuzzLogStatusNotificationRequest(f *testing.F) {
	f.Add(string(types.UploadLogStatusEnumTypeBadMessage))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.LogStatusNotificationRequest()

			var failing []string

			statusItem := types.UploadLogStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := logstatusnotification.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
