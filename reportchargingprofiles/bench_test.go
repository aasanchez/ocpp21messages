//go:build !functional && !integration

package reportchargingprofiles_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/reportchargingprofiles"
)

// BenchmarkNew measures the constructors of ReportChargingProfiles, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ReportChargingProfilesRequest,
		reportchargingprofiles.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.ReportChargingProfilesResponse,
		testutil.NoError(reportchargingprofiles.NewResponse),
	))
}
