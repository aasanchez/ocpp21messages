//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/getinstalledcertificateids"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzGetInstalledCertificateIdsRequest fuzzes the rules of certificateType in
// getinstalledcertificateids.NewRequest.
func FuzzGetInstalledCertificateIdsRequest(f *testing.F) {
	f.Add(string(types.GetCertificateIdUseEnumTypeV2GRootCertificate))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			certificateType string,
		) {
			fields := sample.GetInstalledCertificateIDsRequest()

			var failing []string

			certificateTypeItem := types.GetCertificateIdUseEnumType(
				certificateType,
			)
			certificateTypeBad := !certificateTypeItem.IsValid()
			fields.CertificateType = []types.GetCertificateIdUseEnumType{
				certificateTypeItem,
			}
			failing = failIf(failing, "certificateType", certificateTypeBad)

			_, err := getinstalledcertificateids.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetInstalledCertificateIdsResponse fuzzes the rules of status in
// getinstalledcertificateids.NewResponse.
func FuzzGetInstalledCertificateIdsResponse(f *testing.F) {
	f.Add(string(types.GetInstalledCertificateStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetInstalledCertificateIDsResponse()

			var failing []string

			statusItem := types.GetInstalledCertificateStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getinstalledcertificateids.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
