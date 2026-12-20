//go:build !functional && !integration

package getperiodiceventstream_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getperiodiceventstream"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetPeriodicEventStream, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetPeriodicEventStreamRequest,
		testutil.NoError(getperiodiceventstream.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetPeriodicEventStreamResponse,
		testutil.NoError(getperiodiceventstream.NewResponse),
	))
}
