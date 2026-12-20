//go:build !functional && !integration

package getdisplaymessages_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getdisplaymessages"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_GetDisplayMessages builds each part of GetDisplayMessages from its
// sample, then changes the fields that the caller passed in (one goroutine)
// while the other goroutines compare the message with a second one built from
// the same sample. A message that shared memory with its fields would fail.
func TestRace_GetDisplayMessages(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.GetDisplayMessagesRequest,
			getdisplaymessages.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.GetDisplayMessagesResponse,
			getdisplaymessages.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
