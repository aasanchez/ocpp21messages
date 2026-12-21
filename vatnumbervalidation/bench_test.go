//go:build !functional && !integration

package vatnumbervalidation_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/vatnumbervalidation"
)

// BenchmarkNew measures the constructors of VatNumberValidation, with every
// field set: the rules they check and the copies they make.
func BenchmarkNew(b *testing.B) {
	b.Run("Request", testutil.BenchOf(
		sample.VatNumberValidationRequest,
		vatnumbervalidation.NewRequest,
	))

	b.Run("Response", testutil.BenchOf(
		sample.VatNumberValidationResponse,
		vatnumbervalidation.NewResponse,
	))
}
