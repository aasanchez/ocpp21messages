//go:build !functional && !integration

package getcertificatechainstatus_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/getcertificatechainstatus"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	types "github.com/evcorehq/ocpp21types"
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

const (
	// seedOneItem is a list with one item.
	seedOneItem = 1
	// seedNoItems is an empty list.
	seedNoItems = 0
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
