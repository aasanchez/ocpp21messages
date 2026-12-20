//go:build !functional && !integration

package metervalues_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/metervalues"
)

// BenchmarkNew measures the constructors of MeterValues, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.MeterValuesRequest,
		metervalues.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.MeterValuesResponse,
		testutil.NoError(metervalues.NewResponse),
	))
}
