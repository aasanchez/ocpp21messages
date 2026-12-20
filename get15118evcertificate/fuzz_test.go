//go:build !functional && !integration

package get15118evcertificate_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/get15118evcertificate"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzGet15118EVCertificateRequest fuzzes the rules of action,
// maximumContractCertificateChains and prioritizedEMAIDs in
// get15118evcertificate.NewRequest.
func FuzzGet15118EVCertificateRequest(f *testing.F) {
	const (
		certificateChainsMin      = 0
		certificateChainsBelowMin = -1
		eMAIDsTooMany             = 9
		eMAIDsMaxItems            = 8
	)

	f.Add(
		string(types.CertificateActionEnumTypeInstall),
		certificateChainsMin,
		uint8(seedOneItem),
	)
	f.Add(seedBogus, certificateChainsBelowMin, uint8(eMAIDsTooMany))

	f.Fuzz(
		func(
			t *testing.T,
			action string,
			certificateChains int,
			eMAIDsCount uint8,
		) {
			fields := sample.Get15118EVCertificateRequest()

			var failing []string

			actionItem := types.CertificateActionEnumType(action)
			actionBad := !actionItem.IsValid()
			fields.Action = actionItem
			failing = failIf(failing, "action", actionBad)
			certificateChainsItem := integerOrSkip(t, certificateChains)
			certificateChainsBad := certificateChains < certificateChainsMin
			fields.MaximumContractCertificateChains = &certificateChainsItem
			failing = failIf(
				failing,
				"maximumContractCertificateChains",
				certificateChainsBad,
			)
			fields.PrioritizedEMAIDs = slices.Repeat(
				[]types.IdentifierString255{
					fields.PrioritizedEMAIDs[firstItem],
				},
				int(eMAIDsCount),
			)
			failing = failIf(
				failing,
				"prioritizedEMAIDs",
				int(eMAIDsCount) > eMAIDsMaxItems,
			)

			_, err := get15118evcertificate.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGet15118EVCertificateResponse fuzzes the rules of status and
// remainingContracts in get15118evcertificate.NewResponse.
func FuzzGet15118EVCertificateResponse(f *testing.F) {
	const (
		remainingContractsMin      = 0
		remainingContractsBelowMin = -1
	)

	f.Add(
		string(types.Iso15118EVCertificateStatusEnumTypeAccepted),
		remainingContractsMin,
	)
	f.Add(seedBogus, remainingContractsBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
			remainingContracts int,
		) {
			fields := sample.Get15118EVCertificateResponse()

			var failing []string

			statusItem := types.Iso15118EVCertificateStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)
			remainingContractsItem := integerOrSkip(t, remainingContracts)
			remainingContractsBad := remainingContracts < remainingContractsMin
			fields.RemainingContracts = &remainingContractsItem
			failing = failIf(
				failing,
				"remainingContracts",
				remainingContractsBad,
			)

			_, err := get15118evcertificate.NewResponse(fields)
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

// integerOrSkip returns the Integer for value, or skips the input when
// value is outside the range of the OCPP integer type.
func integerOrSkip(t *testing.T, value int) types.Integer {
	t.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		t.Skip()
	}

	return integer
}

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
