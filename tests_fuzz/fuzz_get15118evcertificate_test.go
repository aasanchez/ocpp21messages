//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/get15118evcertificate"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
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
