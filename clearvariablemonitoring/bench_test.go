//go:build !functional && !integration

package clearvariablemonitoring_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/clearvariablemonitoring"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of ClearVariableMonitoring, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ClearVariableMonitoringRequest,
		clearvariablemonitoring.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.ClearVariableMonitoringResponse,
		clearvariablemonitoring.NewResponse,
	))
}
