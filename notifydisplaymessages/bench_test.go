//go:build !functional && !integration

package notifydisplaymessages_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/notifydisplaymessages"
)

// BenchmarkNew measures the constructors of NotifyDisplayMessages, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.NotifyDisplayMessagesRequest,
		notifydisplaymessages.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.NotifyDisplayMessagesResponse,
		testutil.NoError(notifydisplaymessages.NewResponse),
	))
}
