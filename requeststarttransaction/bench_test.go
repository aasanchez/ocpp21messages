//go:build !functional && !integration

package requeststarttransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/requeststarttransaction"
)

// BenchmarkNew measures the constructors of RequestStartTransaction, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.RequestStartTransactionRequest,
		requeststarttransaction.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.RequestStartTransactionResponse,
		requeststarttransaction.NewResponse,
	))
}
