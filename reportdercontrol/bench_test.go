//go:build !functional && !integration

package reportdercontrol_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/reportdercontrol"
)

// BenchmarkNew measures the constructors of ReportDERControl, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ReportDERControlRequest,
		reportdercontrol.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.ReportDERControlResponse,
		testutil.NoError(reportdercontrol.NewResponse),
	))
}
