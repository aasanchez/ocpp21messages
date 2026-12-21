//go:build !functional && !integration

package unlockconnector_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/unlockconnector"
)

// BenchmarkNew measures the constructors of UnlockConnector, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.UnlockConnectorRequest,
		unlockconnector.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.UnlockConnectorResponse,
		unlockconnector.NewResponse,
	))
}
