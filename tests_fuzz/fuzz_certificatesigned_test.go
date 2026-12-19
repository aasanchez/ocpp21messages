//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/certificatesigned"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzCertificateSignedRequest fuzzes the rules of certificateType in
// certificatesigned.NewRequest.
func FuzzCertificateSignedRequest(f *testing.F) {
	f.Add(string(types.CertificateSigningUseEnumTypeChargingStationCertificate))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			certificateType string,
		) {
			fields := sample.CertificateSignedRequest()

			var failing []string

			certificateTypeItem := types.CertificateSigningUseEnumType(
				certificateType,
			)
			certificateTypeBad := !certificateTypeItem.IsValid()
			fields.CertificateType = &certificateTypeItem
			failing = failIf(failing, "certificateType", certificateTypeBad)

			_, err := certificatesigned.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzCertificateSignedResponse fuzzes the rules of status in
// certificatesigned.NewResponse.
func FuzzCertificateSignedResponse(f *testing.F) {
	f.Add(string(types.CertificateSignedStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.CertificateSignedResponse()

			var failing []string

			statusItem := types.CertificateSignedStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := certificatesigned.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
