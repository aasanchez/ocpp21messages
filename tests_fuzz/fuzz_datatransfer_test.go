//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/datatransfer"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzDataTransferResponse fuzzes the rules of status in
// datatransfer.NewResponse.
func FuzzDataTransferResponse(f *testing.F) {
	f.Add(string(types.DataTransferStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.DataTransferResponse()

			var failing []string

			statusItem := types.DataTransferStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := datatransfer.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
