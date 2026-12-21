//go:build !functional && !integration

package publishfirmware_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/publishfirmware"
)

// BenchmarkNew measures the constructors of PublishFirmware, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.PublishFirmwareRequest,
		publishfirmware.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.PublishFirmwareResponse,
		publishfirmware.NewResponse,
	))
}
