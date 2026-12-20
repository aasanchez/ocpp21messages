//go:build !functional && !integration

package customerinformation_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/customerinformation"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
)

// BenchmarkNew measures the constructors of CustomerInformation, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.CustomerInformationRequest,
		customerinformation.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.CustomerInformationResponse,
		customerinformation.NewResponse,
	))
}
