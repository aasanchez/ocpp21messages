//go:build !functional && !integration

package notifymonitoringreport_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifymonitoringreport"
)

// BenchmarkNew measures the constructors of NotifyMonitoringReport, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyMonitoringReportRequest,
		notifymonitoringreport.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyMonitoringReportResponse,
		testutil.NoError(notifymonitoringreport.NewResponse),
	))
}
