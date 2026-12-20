//go:build !functional && !integration

package getlocallistversion_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getlocallistversion"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetLocalListVersion, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetLocalListVersionRequest,
		testutil.NoError(getlocallistversion.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetLocalListVersionResponse,
		testutil.NoError(getlocallistversion.NewResponse),
	))
}
