//go:build !functional && !integration

package datatransfer_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/datatransfer"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of DataTransfer, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.DataTransferRequest,
		testutil.NoError(datatransfer.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.DataTransferResponse,
		datatransfer.NewResponse,
	))
}
