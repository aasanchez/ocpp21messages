//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/setmonitoringlevel"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzSetMonitoringLevelRequest fuzzes the rules of severity in
// setmonitoringlevel.NewRequest.
func FuzzSetMonitoringLevelRequest(f *testing.F) {
	const (
		severityMin      = 0
		severityMax      = 9
		severityBelowMin = -1
		severityAboveMax = 10
	)

	f.Add(severityMin)
	f.Add(severityMax)
	f.Add(severityBelowMin)
	f.Add(severityAboveMax)

	f.Fuzz(
		func(
			t *testing.T,
			severity int,
		) {
			fields := sample.SetMonitoringLevelRequest()

			var failing []string

			severityItem := integerOrSkip(t, severity)
			severityBad := severity < severityMin || severity > severityMax
			fields.Severity = severityItem
			failing = failIf(failing, "severity", severityBad)

			_, err := setmonitoringlevel.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzSetMonitoringLevelResponse fuzzes the rules of status in
// setmonitoringlevel.NewResponse.
func FuzzSetMonitoringLevelResponse(f *testing.F) {
	f.Add(string(types.GenericStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.SetMonitoringLevelResponse()

			var failing []string

			statusItem := types.GenericStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := setmonitoringlevel.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
