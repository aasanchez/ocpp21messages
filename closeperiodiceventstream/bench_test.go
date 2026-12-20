//go:build !functional && !integration

package closeperiodiceventstream_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/closeperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of ClosePeriodicEventStream, with
// every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ClosePeriodicEventStreamRequest,
		closeperiodiceventstream.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.ClosePeriodicEventStreamResponse,
		testutil.NoError(closeperiodiceventstream.NewResponse),
	))
}
