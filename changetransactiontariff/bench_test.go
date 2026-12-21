//go:build !functional && !integration

package changetransactiontariff_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/changetransactiontariff"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of ChangeTransactionTariff, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ChangeTransactionTariffRequest,
		testutil.NoError(changetransactiontariff.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.ChangeTransactionTariffResponse,
		changetransactiontariff.NewResponse,
	))
}
