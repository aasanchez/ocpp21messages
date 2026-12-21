//go:build !functional && !integration

package openperiodiceventstream_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/openperiodiceventstream"
)

// BenchmarkNew measures the constructors of OpenPeriodicEventStream, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.OpenPeriodicEventStreamRequest,
		testutil.NoError(openperiodiceventstream.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.OpenPeriodicEventStreamResponse,
		openperiodiceventstream.NewResponse,
	))
}
