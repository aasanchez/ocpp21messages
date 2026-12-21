//go:build !functional && !integration

package afrrsignal_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/afrrsignal"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of AFRRSignal, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.AFRRSignalRequest,
		testutil.NoError(afrrsignal.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.AFRRSignalResponse,
		afrrsignal.NewResponse,
	))
}
