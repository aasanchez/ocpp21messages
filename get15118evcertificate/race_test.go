//go:build !functional && !integration

package get15118evcertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/get15118evcertificate"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_Get15118EVCertificate builds each part of Get15118EVCertificate from
// its sample, then changes the fields that the caller passed in (one goroutine)
// while the other goroutines compare the message with a second one built from
// the same sample. A message that shared memory with its fields would fail.
func TestRace_Get15118EVCertificate(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.Get15118EVCertificateRequest,
			get15118evcertificate.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.Get15118EVCertificateResponse,
			get15118evcertificate.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
