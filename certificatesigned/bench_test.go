//go:build !functional && !integration

package certificatesigned_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/certificatesigned"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of CertificateSigned, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.CertificateSignedRequest,
		certificatesigned.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.CertificateSignedResponse,
		certificatesigned.NewResponse,
	))
}
