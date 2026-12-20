//go:build !functional && !integration

package getlog_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getlog"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetLog, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetLogRequest,
		getlog.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetLogResponse,
		getlog.NewResponse,
	))
}
