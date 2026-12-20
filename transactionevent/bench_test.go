//go:build !functional && !integration

package transactionevent_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/transactionevent"
)

// BenchmarkNew measures the constructors of TransactionEvent, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.TransactionEventRequest,
		transactionevent.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.TransactionEventResponse,
		transactionevent.NewResponse,
	))
}
