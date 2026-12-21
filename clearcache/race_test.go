//go:build !functional && !integration

package clearcache_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/clearcache"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_ClearCache builds each part of ClearCache from its sample, then
// changes the fields that the caller passed in (one goroutine) while the other
// goroutines compare the message with a second one built from the same sample.
// A message that shared memory with its fields would fail.
func TestRace_ClearCache(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.ClearCacheRequest,
			testutil.NoError(clearcache.NewRequest),
		),
		"Response": testutil.RaceOf(
			sample.ClearCacheResponse,
			clearcache.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
