//go:build !functional && !integration

package notifysettlement_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifysettlement"
)

// BenchmarkNew measures the constructors of NotifySettlement, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifySettlementRequest,
		notifysettlement.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifySettlementResponse,
		testutil.NoError(notifysettlement.NewResponse),
	))
}
