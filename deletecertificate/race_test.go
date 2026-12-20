//go:build !functional && !integration

package deletecertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/deletecertificate"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// TestRace_DeleteCertificate builds each part of DeleteCertificate from its
// sample, then changes the fields that the caller passed in (one goroutine)
// while the other goroutines compare the message with a second one built from
// the same sample. A message that shared memory with its fields would fail.
func TestRace_DeleteCertificate(t *testing.T) {
	t.Parallel()

	tests := map[string]func(*testing.T){
		"Request": testutil.RaceOf(
			sample.DeleteCertificateRequest,
			deletecertificate.NewRequest,
		),
		"Response": testutil.RaceOf(
			sample.DeleteCertificateResponse,
			deletecertificate.NewResponse,
		),
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			test(t)
		})
	}
}
