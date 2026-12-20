//go:build !functional && !integration

package setvariables_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/setvariables"
)

// BenchmarkNew measures the constructors of SetVariables, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SetVariablesRequest,
		setvariables.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.SetVariablesResponse,
		setvariables.NewResponse,
	))
}
