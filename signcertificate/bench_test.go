//go:build !functional && !integration

package signcertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/signcertificate"
)

// BenchmarkNew measures the constructors of SignCertificate, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SignCertificateRequest,
		signcertificate.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.SignCertificateResponse,
		signcertificate.NewResponse,
	))
}
