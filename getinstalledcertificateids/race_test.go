//go:build !functional && !integration

package getinstalledcertificateids_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_GetInstalledCertificateIDs builds each part of
// GetInstalledCertificateIDs from its sample, then changes the fields that the
// caller passed in (one goroutine) while the other goroutines compare the
// message with a second one built from the same sample. A message that shared
// memory with its fields would fail.
func TestRace_GetInstalledCertificateIDs(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.GetInstalledCertificateIDsRequest,
			getinstalledcertificateids.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.GetInstalledCertificateIDsResponse,
			getinstalledcertificateids.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
