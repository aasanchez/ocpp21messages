//go:build !functional && !integration

package getvariables_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getvariables"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetVariables, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetVariablesRequest,
		getvariables.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetVariablesResponse,
		getvariables.NewResponse,
	))
}
