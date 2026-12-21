//go:build !functional && !integration

package adjustperiodiceventstream_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/adjustperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of AdjustPeriodicEventStream, with
// every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.AdjustPeriodicEventStreamRequest,
		adjustperiodiceventstream.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.AdjustPeriodicEventStreamResponse,
		adjustperiodiceventstream.NewResponse,
	))
}
