//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/clearcache"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzClearCacheResponse fuzzes the rules of status in clearcache.NewResponse.
func FuzzClearCacheResponse(f *testing.F) {
	f.Add(string(types.ClearCacheStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.ClearCacheResponse()

			var failing []string

			statusItem := types.ClearCacheStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := clearcache.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
