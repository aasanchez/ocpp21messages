//go:build !functional && !integration

package updatefirmware_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/updatefirmware"
)

// BenchmarkNew measures the constructors of UpdateFirmware, with every field
// set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.UpdateFirmwareRequest,
		updatefirmware.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.UpdateFirmwareResponse,
		updatefirmware.NewResponse,
	))
}
