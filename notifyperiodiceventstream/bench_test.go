//go:build !functional && !integration

package notifyperiodiceventstream_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyperiodiceventstream"
)

// BenchmarkNew measures the constructors of NotifyPeriodicEventStream, with
// every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyPeriodicEventStreamRequest,
		notifyperiodiceventstream.NewRequest,
	))
}
