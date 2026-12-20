//go:build !functional && !integration

package reset_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/reset"
)

// BenchmarkNew measures the constructors of Reset, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ResetRequest,
		reset.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.ResetResponse,
		reset.NewResponse,
	))
}
