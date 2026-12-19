//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/reportchargingprofiles"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzReportChargingProfilesRequest fuzzes the rules of evseId and
// chargingProfile in reportchargingprofiles.NewRequest.
func FuzzReportChargingProfilesRequest(f *testing.F) {
	const (
		evseIdMin               = 0
		evseIdBelowMin          = -1
		chargingProfileMinItems = 1
	)

	f.Add(evseIdMin, uint8(seedOneItem))
	f.Add(evseIdBelowMin, uint8(seedNoItems))

	f.Fuzz(
		func(
			t *testing.T,
			evseId int,
			chargingProfileCount uint8,
		) {
			fields := sample.ReportChargingProfilesRequest()

			var failing []string

			evseIdItem := integerOrSkip(t, evseId)
			evseIdBad := evseId < evseIdMin
			fields.EvseId = evseIdItem
			failing = failIf(failing, "evseId", evseIdBad)
			fields.ChargingProfile = slices.Repeat(
				[]types.ChargingProfileType{fields.ChargingProfile[firstItem]},
				int(chargingProfileCount),
			)
			failing = failIf(
				failing,
				"chargingProfile",
				int(chargingProfileCount) < chargingProfileMinItems,
			)

			_, err := reportchargingprofiles.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
