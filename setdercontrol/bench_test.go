//go:build !functional && !integration

package setdercontrol_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/setdercontrol"
)

// BenchmarkNew measures the constructors of SetDERControl, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SetDERControlRequest,
		setdercontrol.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.SetDERControlResponse,
		setdercontrol.NewResponse,
	))
}
