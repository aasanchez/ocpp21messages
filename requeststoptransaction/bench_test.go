//go:build !functional && !integration

package requeststoptransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/requeststoptransaction"
)

// BenchmarkNew measures the constructors of RequestStopTransaction, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.RequestStopTransactionRequest,
		testutil.NoError(requeststoptransaction.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.RequestStopTransactionResponse,
		requeststoptransaction.NewResponse,
	))
}
