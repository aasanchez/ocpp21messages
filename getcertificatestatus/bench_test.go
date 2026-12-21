//go:build !functional && !integration

package getcertificatestatus_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getcertificatestatus"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetCertificateStatus, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetCertificateStatusRequest,
		getcertificatestatus.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetCertificateStatusResponse,
		getcertificatestatus.NewResponse,
	))
}
