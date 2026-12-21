//go:build !functional && !integration

package get15118evcertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/get15118evcertificate"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of Get15118EVCertificate, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.Get15118EVCertificateRequest,
		get15118evcertificate.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.Get15118EVCertificateResponse,
		get15118evcertificate.NewResponse,
	))
}
