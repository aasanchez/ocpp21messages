//go:build !functional && !integration

package gettransactionstatus_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/gettransactionstatus"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetTransactionStatus, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetTransactionStatusRequest,
		testutil.NoError(gettransactionstatus.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetTransactionStatusResponse,
		testutil.NoError(gettransactionstatus.NewResponse),
	))
}
