//go:build !functional && !integration

package gettariffs_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/gettariffs"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetTariffs, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetTariffsRequest,
		gettariffs.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetTariffsResponse,
		gettariffs.NewResponse,
	))
}
