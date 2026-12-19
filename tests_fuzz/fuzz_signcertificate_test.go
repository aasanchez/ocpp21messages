//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/signcertificate"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzSignCertificateRequest fuzzes the rules of certificateType in
// signcertificate.NewRequest.
func FuzzSignCertificateRequest(f *testing.F) {
	f.Add(string(types.CertificateSigningUseEnumTypeChargingStationCertificate))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			certificateType string,
		) {
			fields := sample.SignCertificateRequest()

			var failing []string

			certificateTypeItem := types.CertificateSigningUseEnumType(
				certificateType,
			)
			certificateTypeBad := !certificateTypeItem.IsValid()
			fields.CertificateType = &certificateTypeItem
			failing = failIf(failing, "certificateType", certificateTypeBad)

			_, err := signcertificate.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzSignCertificateResponse fuzzes the rules of status in
// signcertificate.NewResponse.
func FuzzSignCertificateResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.SignCertificateResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := signcertificate.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
