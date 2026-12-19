//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/unpublishfirmware"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzUnpublishFirmwareResponse fuzzes the rules of status in
// unpublishfirmware.NewResponse.
func FuzzUnpublishFirmwareResponse(f *testing.F) {
	f.Add(string(types.UnpublishFirmwareStatusEnumTypeDownloadOngoing))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.UnpublishFirmwareResponse()

			var failing []string

			statusItem := types.UnpublishFirmwareStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := unpublishfirmware.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
