//go:build !functional && !integration

package notifycustomerinformation_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifycustomerinformation"
)

// TestRace_NotifyCustomerInformation builds each part of
// NotifyCustomerInformation from its sample, then changes the fields that the
// caller passed in (one goroutine) while the other goroutines compare the
// message with a second one built from the same sample. A message that shared
// memory with its fields would fail.
func TestRace_NotifyCustomerInformation(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.NotifyCustomerInformationRequest,
			notifycustomerinformation.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.NotifyCustomerInformationResponse,
			testutil.NoError(notifycustomerinformation.NewResponse),
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
