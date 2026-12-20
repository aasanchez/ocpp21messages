//go:build !functional && !integration

package clearcache_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/clearcache"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of ClearCache, with every field set:
// the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ClearCacheRequest,
		testutil.NoError(clearcache.NewRequest),
	))

	b.Run("Response", testutil.BenchOf(
		sample.ClearCacheResponse,
		clearcache.NewResponse,
	))
}
