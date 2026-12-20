//go:build !functional && !integration

package getcertificatechainstatus_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getcertificatechainstatus"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetCertificateChainStatus, with
// every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetCertificateChainStatusRequest,
		getcertificatechainstatus.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetCertificateChainStatusResponse,
		getcertificatechainstatus.NewResponse,
	))
}
