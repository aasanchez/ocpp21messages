//go:build !functional && !integration

package getchargingprofiles_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getchargingprofiles"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_GetChargingProfiles builds each part of GetChargingProfiles from its
// sample, then changes the fields that the caller passed in (one goroutine)
// while the other goroutines compare the message with a second one built from
// the same sample. A message that shared memory with its fields would fail.
func TestRace_GetChargingProfiles(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.GetChargingProfilesRequest,
			getchargingprofiles.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.GetChargingProfilesResponse,
			getchargingprofiles.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
