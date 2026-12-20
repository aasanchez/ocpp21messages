//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getcertificatestatus"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzGetCertificateStatusResponse fuzzes the rules of status in
// getcertificatestatus.NewResponse.
func FuzzGetCertificateStatusResponse(f *testing.F) {
	f.Add(string(types.GetCertificateStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetCertificateStatusResponse()

			var failing []string

			statusItem := types.GetCertificateStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getcertificatestatus.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
