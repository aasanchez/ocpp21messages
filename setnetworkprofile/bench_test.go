//go:build !functional && !integration

package setnetworkprofile_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/setnetworkprofile"
)

// BenchmarkNew measures the constructors of SetNetworkProfile, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SetNetworkProfileRequest,
		setnetworkprofile.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.SetNetworkProfileResponse,
		setnetworkprofile.NewResponse,
	))
}
