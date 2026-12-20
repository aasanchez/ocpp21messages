//go:build !functional && !integration

package setmonitoringlevel_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/setmonitoringlevel"
)

// BenchmarkNew measures the constructors of SetMonitoringLevel, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SetMonitoringLevelRequest,
		setmonitoringlevel.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.SetMonitoringLevelResponse,
		setmonitoringlevel.NewResponse,
	))
}
