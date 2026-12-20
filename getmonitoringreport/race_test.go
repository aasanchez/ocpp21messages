//go:build !functional && !integration

package getmonitoringreport_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getmonitoringreport"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_GetMonitoringReport builds each part of GetMonitoringReport from its
// sample, then changes the fields that the caller passed in (one goroutine)
// while the other goroutines compare the message with a second one built from
// the same sample. A message that shared memory with its fields would fail.
func TestRace_GetMonitoringReport(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.GetMonitoringReportRequest,
			getmonitoringreport.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.GetMonitoringReportResponse,
			getmonitoringreport.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
