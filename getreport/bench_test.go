//go:build !functional && !integration

package getreport_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getreport"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetReport, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetReportRequest,
		getreport.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetReportResponse,
		getreport.NewResponse,
	))
}
