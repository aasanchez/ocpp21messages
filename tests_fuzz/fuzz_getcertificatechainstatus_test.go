//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/getcertificatechainstatus"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzGetCertificateChainStatusRequest fuzzes the rules of
// certificateStatusRequests in getcertificatechainstatus.NewRequest.
func FuzzGetCertificateChainStatusRequest(f *testing.F) {
	const (
		statusRequestsMinItems = 1
		statusRequestsMaxItems = 4
	)

	f.Add(uint8(seedOneItem))
	f.Add(uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			statusRequestsCount uint8,
		) {
			fields := sample.GetCertificateChainStatusRequest()

			var failing []string

			fields.CertificateStatusRequests = slices.Repeat(
				[]types.CertificateStatusRequestInfoType{
					fields.CertificateStatusRequests[firstItem],
				},
				int(statusRequestsCount),
			)
			failing = failIf(
				failing,
				"certificateStatusRequests",
				int(statusRequestsCount) < statusRequestsMinItems ||
					int(statusRequestsCount) > statusRequestsMaxItems,
			)

			_, err := getcertificatechainstatus.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetCertificateChainStatusResponse fuzzes the rules of certificateStatus
// in getcertificatechainstatus.NewResponse.
func FuzzGetCertificateChainStatusResponse(f *testing.F) {
	const (
		certificateStatusMinItems = 1
		certificateStatusMaxItems = 4
	)

	f.Add(uint8(seedOneItem))
	f.Add(uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			certificateStatusCount uint8,
		) {
			fields := sample.GetCertificateChainStatusResponse()

			var failing []string

			fields.CertificateStatus = slices.Repeat(
				[]types.CertificateStatusType{
					fields.CertificateStatus[firstItem],
				},
				int(certificateStatusCount),
			)
			failing = failIf(
				failing,
				"certificateStatus",
				int(certificateStatusCount) < certificateStatusMinItems ||
					int(certificateStatusCount) > certificateStatusMaxItems,
			)

			_, err := getcertificatechainstatus.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
