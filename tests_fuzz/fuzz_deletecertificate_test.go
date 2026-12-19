//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/deletecertificate"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzDeleteCertificateResponse fuzzes the rules of status in
// deletecertificate.NewResponse.
func FuzzDeleteCertificateResponse(f *testing.F) {
	f.Add(string(types.DeleteCertificateStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.DeleteCertificateResponse()

			var failing []string

			statusItem := types.DeleteCertificateStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := deletecertificate.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
