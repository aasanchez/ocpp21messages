//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/getlog"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzGetLogRequest fuzzes the rules of logType and retries in
// getlog.NewRequest.
func FuzzGetLogRequest(f *testing.F) {
	const (
		retriesMin      = 0
		retriesBelowMin = -1
	)

	f.Add(string(types.LogEnumTypeDiagnosticsLog), retriesMin)
	f.Add(seedBogus, retriesBelowMin)

	f.Fuzz(
		func(
			t *testing.T,
			logType string,
			retries int,
		) {
			fields := sample.GetLogRequest()

			var failing []string

			logTypeItem := types.LogEnumType(logType)
			logTypeBad := !logTypeItem.IsValid()
			fields.LogType = logTypeItem
			failing = failIf(failing, "logType", logTypeBad)
			retriesItem := integerOrSkip(t, retries)
			retriesBad := retries < retriesMin
			fields.Retries = &retriesItem
			failing = failIf(failing, "retries", retriesBad)

			_, err := getlog.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetLogResponse fuzzes the rules of status in getlog.NewResponse.
func FuzzGetLogResponse(f *testing.F) {
	f.Add(string(types.LogStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetLogResponse()

			var failing []string

			statusItem := types.LogStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getlog.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
