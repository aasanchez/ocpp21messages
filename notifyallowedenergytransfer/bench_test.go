//go:build !functional && !integration

package notifyallowedenergytransfer_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer"
)

// BenchmarkNew measures the constructors of NotifyAllowedEnergyTransfer, with
// every field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyAllowedEnergyTransferRequest,
		notifyallowedenergytransfer.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyAllowedEnergyTransferResponse,
		notifyallowedenergytransfer.NewResponse,
	))
}
