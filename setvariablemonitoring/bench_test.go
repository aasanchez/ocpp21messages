//go:build !functional && !integration

package setvariablemonitoring_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/setvariablemonitoring"
)

// BenchmarkNew measures the constructors of SetVariableMonitoring, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SetVariableMonitoringRequest,
		setvariablemonitoring.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.SetVariableMonitoringResponse,
		setvariablemonitoring.NewResponse,
	))
}
