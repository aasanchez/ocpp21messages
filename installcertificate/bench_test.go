//go:build !functional && !integration

package installcertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/installcertificate"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of InstallCertificate, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.InstallCertificateRequest,
		installcertificate.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.InstallCertificateResponse,
		installcertificate.NewResponse,
	))
}
