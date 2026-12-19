//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/authorize"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzAuthorizeRequest fuzzes the rules of iso15118CertificateHashData in
// authorize.NewRequest.
func FuzzAuthorizeRequest(f *testing.F) {
	const (
		hashDataTooMany  = 5
		hashDataMaxItems = 4
	)

	f.Add(uint8(seedOneItem))
	f.Add(uint8(hashDataTooMany))

	f.Fuzz(
		func(
			t *testing.T,
			hashDataCount uint8,
		) {
			fields := sample.AuthorizeRequest()

			var failing []string

			fields.Iso15118CertificateHashData = slices.Repeat(
				[]types.OCSPRequestDataType{
					fields.Iso15118CertificateHashData[firstItem],
				},
				int(hashDataCount),
			)
			failing = failIf(
				failing,
				"iso15118CertificateHashData",
				int(hashDataCount) > hashDataMaxItems,
			)

			_, err := authorize.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzAuthorizeResponse fuzzes the rules of certificateStatus and
// allowedEnergyTransfer in authorize.NewResponse.
func FuzzAuthorizeResponse(f *testing.F) {
	f.Add(
		string(types.AuthorizeCertificateStatusEnumTypeAccepted),
		string(types.EnergyTransferModeEnumTypeACsinglephase),
	)
	f.Add(seedBogus, seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			certificateStatus string,
			energyTransfer string,
		) {
			fields := sample.AuthorizeResponse()

			var failing []string

			certificateStatusItem := types.AuthorizeCertificateStatusEnumType(
				certificateStatus,
			)
			certificateStatusBad := !certificateStatusItem.IsValid()
			fields.CertificateStatus = &certificateStatusItem
			failing = failIf(failing, "certificateStatus", certificateStatusBad)
			energyTransferItem := types.EnergyTransferModeEnumType(
				energyTransfer,
			)
			energyTransferBad := !energyTransferItem.IsValid()
			fields.AllowedEnergyTransfer = []types.EnergyTransferModeEnumType{
				energyTransferItem,
			}
			failing = failIf(
				failing,
				"allowedEnergyTransfer",
				energyTransferBad,
			)

			_, err := authorize.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
