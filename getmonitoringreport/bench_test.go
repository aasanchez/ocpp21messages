//go:build !functional && !integration

package getmonitoringreport_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getmonitoringreport"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetMonitoringReport, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetMonitoringReportRequest,
		getmonitoringreport.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetMonitoringReportResponse,
		getmonitoringreport.NewResponse,
	))
}
