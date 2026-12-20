//go:build !functional && !integration

package getbasereport_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getbasereport"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetBaseReport, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetBaseReportRequest,
		getbasereport.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetBaseReportResponse,
		getbasereport.NewResponse,
	))
}
