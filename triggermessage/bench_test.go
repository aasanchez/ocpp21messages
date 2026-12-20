//go:build !functional && !integration

package triggermessage_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/triggermessage"
)

// BenchmarkNew measures the constructors of TriggerMessage, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.TriggerMessageRequest,
		triggermessage.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.TriggerMessageResponse,
		triggermessage.NewResponse,
	))
}
