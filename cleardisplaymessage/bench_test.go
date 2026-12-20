//go:build !functional && !integration

package cleardisplaymessage_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/cleardisplaymessage"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of ClearDisplayMessage, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.ClearDisplayMessageRequest,
		cleardisplaymessage.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.ClearDisplayMessageResponse,
		cleardisplaymessage.NewResponse,
	))
}
