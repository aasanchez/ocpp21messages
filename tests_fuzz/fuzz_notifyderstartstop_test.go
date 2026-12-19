//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/notifyderstartstop"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzNotifyDERStartStopRequest fuzzes the rules of supersededIds in
// notifyderstartstop.NewRequest.
func FuzzNotifyDERStartStopRequest(f *testing.F) {
	const (
		iDsTooMany  = 25
		iDsMaxItems = 24
	)

	f.Add(uint8(seedOneItem))
	f.Add(uint8(iDsTooMany))

	f.Fuzz(
		func(
			t *testing.T,
			iDsCount uint8,
		) {
			fields := sample.NotifyDERStartStopRequest()

			var failing []string

			fields.SupersededIds = slices.Repeat(
				[]types.IdentifierString36{fields.SupersededIds[firstItem]},
				int(iDsCount),
			)
			failing = failIf(
				failing,
				"supersededIds",
				int(iDsCount) > iDsMaxItems,
			)

			_, err := notifyderstartstop.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}
