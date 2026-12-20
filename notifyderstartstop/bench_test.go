//go:build !functional && !integration

package notifyderstartstop_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyderstartstop"
)

// BenchmarkNew measures the constructors of NotifyDERStartStop, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyDERStartStopRequest,
		notifyderstartstop.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyDERStartStopResponse,
		testutil.NoError(notifyderstartstop.NewResponse),
	))
}
