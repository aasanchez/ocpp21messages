//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/firmwarestatusnotification"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzFirmwareStatusNotificationRequest fuzzes the rules of status in
// firmwarestatusnotification.NewRequest.
func FuzzFirmwareStatusNotificationRequest(f *testing.F) {
	f.Add(string(types.FirmwareStatusEnumTypeDownloaded))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.FirmwareStatusNotificationRequest()

			var failing []string

			statusItem := types.FirmwareStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := firmwarestatusnotification.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
