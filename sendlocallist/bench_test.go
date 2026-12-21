//go:build !functional && !integration

package sendlocallist_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/sendlocallist"
)

// BenchmarkNew measures the constructors of SendLocalList, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SendLocalListRequest,
		sendlocallist.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.SendLocalListResponse,
		sendlocallist.NewResponse,
	))
}
