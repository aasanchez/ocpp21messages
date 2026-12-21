//go:build !functional && !integration

package getdercontrol_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getdercontrol"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetDERControl, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetDERControlRequest,
		getdercontrol.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetDERControlResponse,
		getdercontrol.NewResponse,
	))
}
