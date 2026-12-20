//go:build !functional && !integration

package setdisplaymessage_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/setdisplaymessage"
)

// BenchmarkNew measures the constructors of SetDisplayMessage, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.SetDisplayMessageRequest,
		setdisplaymessage.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.SetDisplayMessageResponse,
		setdisplaymessage.NewResponse,
	))
}
