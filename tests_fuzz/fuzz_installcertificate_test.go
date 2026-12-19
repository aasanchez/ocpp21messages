//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/installcertificate"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzInstallCertificateRequest fuzzes the rules of certificateType in
// installcertificate.NewRequest.
func FuzzInstallCertificateRequest(f *testing.F) {
	f.Add(string(types.InstallCertificateUseEnumTypeV2GRootCertificate))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			certificateType string,
		) {
			fields := sample.InstallCertificateRequest()

			var failing []string

			certificateTypeItem := types.InstallCertificateUseEnumType(
				certificateType,
			)
			certificateTypeBad := !certificateTypeItem.IsValid()
			fields.CertificateType = certificateTypeItem
			failing = failIf(failing, "certificateType", certificateTypeBad)

			_, err := installcertificate.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzInstallCertificateResponse fuzzes the rules of status in
// installcertificate.NewResponse.
func FuzzInstallCertificateResponse(f *testing.F) {
	f.Add(string(types.InstallCertificateStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.InstallCertificateResponse()

			var failing []string

			statusItem := types.InstallCertificateStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := installcertificate.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
