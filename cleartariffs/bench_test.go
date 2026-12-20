//go:build !functional && !integration

package cleartariffs_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/cleartariffs"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of ClearTariffs, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ClearTariffsRequest,
		cleartariffs.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.ClearTariffsResponse,
		cleartariffs.NewResponse,
	))
}
