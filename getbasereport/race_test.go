//go:build !functional && !integration

package getbasereport_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getbasereport"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_GetBaseReport builds each part of GetBaseReport from its sample,
// then changes the fields that the caller passed in (one goroutine) while the
// other goroutines compare the message with a second one built from the same
// sample. A message that shared memory with its fields would fail.
func TestRace_GetBaseReport(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.GetBaseReportRequest,
			getbasereport.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.GetBaseReportResponse,
			getbasereport.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
