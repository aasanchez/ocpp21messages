//go:build !functional && !integration

package notifyevchargingneeds_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyevchargingneeds"
)

// BenchmarkNew measures the constructors of NotifyEVChargingNeeds, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyEVChargingNeedsRequest,
		notifyevchargingneeds.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyEVChargingNeedsResponse,
		notifyevchargingneeds.NewResponse,
	))
}
