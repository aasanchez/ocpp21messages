//go:build !functional && !integration

package deletecertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/deletecertificate"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of DeleteCertificate, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.DeleteCertificateRequest,
		deletecertificate.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.DeleteCertificateResponse,
		deletecertificate.NewResponse,
	))
}
