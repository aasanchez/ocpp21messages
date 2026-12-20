//go:build !functional && !integration

package authorize_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/authorize"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	types "github.com/evcorehq/ocpp21types"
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

const (
	// seedBogus is not a value of any enumeration.
	seedBogus = "Bogus"
	// seedOneItem is a list with one item.
	seedOneItem = 1
	// firstItem is the index of the first item of a list.
	firstItem = 0
)

// failIf returns failing with field added when broken is true.
//
//nolint:revive // broken is the result of a rule, not a mode.
func failIf(failing []string, field string, broken bool) []string {
	if broken && !slices.Contains(failing, field) {
		return append(failing, field)
	}

	return failing
}

// requireFailing fails the test unless err is nil when failing is nil,
// and otherwise holds a [*types.ValidationError] for each field of failing
// and none for another field.
func requireFailing(t *testing.T, err error, failing []string) {
	t.Helper()

	if failing == nil {
		if err != nil {
			t.Fatalf("error = %v, want nil", err)
		}

		return
	}

	seen := failingSeen(t, err, failing)

	for _, field := range failing {
		if !seen[field] {
			t.Fatalf("error = %v, want an error for %q", err, field)
		}
	}
}

// failingSeen returns the fields of failing that err has an error for,
// and fails the test for an error of another field.
func failingSeen(t *testing.T, err error, failing []string) map[string]bool {
	t.Helper()

	seen := map[string]bool{}

	for _, validationErr := range types.ValidationErrors(err) {
		field := owner(validationErr.Field, failing)
		if field == "" {
			t.Fatalf("Field = %q, want one of %q", validationErr.Field, failing)
		}

		seen[field] = true
	}

	return seen
}

// owner returns the field of failing that path is, or is inside, and ""
// when there is none.
func owner(path string, failing []string) string {
	for _, field := range failing {
		if path == field ||
			strings.HasPrefix(path, field+".") ||
			strings.HasPrefix(path, field+"[") {
			return field
		}
	}

	return ""
}
