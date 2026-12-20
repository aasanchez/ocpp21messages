//go:build !functional && !integration

package getinstalledcertificateids_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetInstalledCertificateIDs, with
// every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetInstalledCertificateIDsRequest,
		getinstalledcertificateids.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetInstalledCertificateIDsResponse,
		getinstalledcertificateids.NewResponse,
	))
}
