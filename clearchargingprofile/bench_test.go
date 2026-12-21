//go:build !functional && !integration

package clearchargingprofile_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/clearchargingprofile"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of ClearChargingProfile, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ClearChargingProfileRequest,
		testutil.NoError(clearchargingprofile.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.ClearChargingProfileResponse,
		clearchargingprofile.NewResponse,
	))
}
