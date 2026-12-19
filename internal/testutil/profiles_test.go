package testutil_test

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil"
	types "github.com/aasanchez/ocpp21types"
)

func TestTxProfile(t *testing.T) {
	t.Parallel()

	testutil.RequireEqual(
		t,
		"ChargingProfilePurpose",
		testutil.TxProfile().ChargingProfilePurpose(),
		types.ChargingProfilePurposeEnumTypeTxProfile,
	)
}
