//go:build !functional && !integration

package getlog_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getlog"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_GetLog builds each part of GetLog from its sample, then changes
// the fields that the caller passed in (one goroutine) while the other
// goroutines compare the message with a second one built from the same
// sample. A message that shared memory with its fields would fail.
func TestRace_GetLog(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.GetLogRequest,
			getlog.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.GetLogResponse,
			getlog.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
