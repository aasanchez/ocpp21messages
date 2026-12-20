//go:build !functional && !integration

package notifyevent_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyevent"
)

// BenchmarkNew measures the constructors of NotifyEvent, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyEventRequest,
		notifyevent.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyEventResponse,
		testutil.NoError(notifyevent.NewResponse),
	))
}
