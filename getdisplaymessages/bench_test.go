//go:build !functional && !integration

package getdisplaymessages_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getdisplaymessages"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of GetDisplayMessages, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.GetDisplayMessagesRequest,
		getdisplaymessages.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.GetDisplayMessagesResponse,
		getdisplaymessages.NewResponse,
	))
}
