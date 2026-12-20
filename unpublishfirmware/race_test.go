//go:build !functional && !integration

package unpublishfirmware_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/unpublishfirmware"
)

// TestRace_UnpublishFirmware builds each part of UnpublishFirmware from its
// sample, then changes the fields that the caller passed in (one goroutine)
// while the other goroutines compare the message with a second one built from
// the same sample. A message that shared memory with its fields would fail.
func TestRace_UnpublishFirmware(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.UnpublishFirmwareRequest,
			testutil.NoError(unpublishfirmware.NewRequest),
		),
		"Response": testutil.RaceOf(
			sample.UnpublishFirmwareResponse,
			unpublishfirmware.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
