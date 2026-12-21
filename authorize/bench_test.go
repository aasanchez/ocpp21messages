//go:build !functional && !integration

package authorize_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/authorize"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of Authorize, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.AuthorizeRequest,
		authorize.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.AuthorizeResponse,
		authorize.NewResponse,
	))
}
