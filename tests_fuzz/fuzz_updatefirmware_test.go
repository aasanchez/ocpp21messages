//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/updatefirmware"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzUpdateFirmwareRequest fuzzes the rules of retries in
// updatefirmware.NewRequest.
func FuzzUpdateFirmwareRequest(f *testing.F) {
	const (
		retriesMin      = 0
		retriesBelowMin = -1
	)

	f.Add(retriesMin)
	f.Add(retriesBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			retries int,
		) {
			fields := sample.UpdateFirmwareRequest()

			var failing []string

			retriesItem := integerOrSkip(t, retries)
			retriesBad := retries < retriesMin
			fields.Retries = &retriesItem
			failing = failIf(failing, "retries", retriesBad)

			_, err := updatefirmware.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzUpdateFirmwareResponse fuzzes the rules of status in
// updatefirmware.NewResponse.
func FuzzUpdateFirmwareResponse(f *testing.F) {
	f.Add(string(types.UpdateFirmwareStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.UpdateFirmwareResponse()

			var failing []string

			statusItem := types.UpdateFirmwareStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := updatefirmware.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
