//go:build !functional && !integration

package setmonitoringbase_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/setmonitoringbase"
)

// BenchmarkNew measures the constructors of SetMonitoringBase, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SetMonitoringBaseRequest,
		setmonitoringbase.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.SetMonitoringBaseResponse,
		setmonitoringbase.NewResponse,
	))
}
