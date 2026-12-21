//go:build !functional && !integration

package notifyreport_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyreport"
)

// BenchmarkNew measures the constructors of NotifyReport, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyReportRequest,
		notifyreport.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyReportResponse,
		testutil.NoError(notifyreport.NewResponse),
	))
}
