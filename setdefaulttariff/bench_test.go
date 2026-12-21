//go:build !functional && !integration

package setdefaulttariff_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/setdefaulttariff"
)

// BenchmarkNew measures the constructors of SetDefaultTariff, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SetDefaultTariffRequest,
		setdefaulttariff.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.SetDefaultTariffResponse,
		setdefaulttariff.NewResponse,
	))
}
