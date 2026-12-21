//go:build !functional && !integration

package setchargingprofile_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/setchargingprofile"
)

// BenchmarkNew measures the constructors of SetChargingProfile, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SetChargingProfileRequest,
		setchargingprofile.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.SetChargingProfileResponse,
		setchargingprofile.NewResponse,
	))
}
