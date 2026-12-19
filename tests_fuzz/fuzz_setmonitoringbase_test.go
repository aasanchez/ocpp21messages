//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/setmonitoringbase"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzSetMonitoringBaseRequest fuzzes the rules of monitoringBase in
// setmonitoringbase.NewRequest.
func FuzzSetMonitoringBaseRequest(f *testing.F) {
	f.Add(string(types.MonitoringBaseEnumTypeAll))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			monitoringBase string,
		) {
			fields := sample.SetMonitoringBaseRequest()

			var failing []string

			monitoringBaseItem := types.MonitoringBaseEnumType(monitoringBase)
			monitoringBaseBad := !monitoringBaseItem.IsValid()
			fields.MonitoringBase = monitoringBaseItem
			failing = failIf(failing, "monitoringBase", monitoringBaseBad)

			_, err := setmonitoringbase.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzSetMonitoringBaseResponse fuzzes the rules of status in
// setmonitoringbase.NewResponse.
func FuzzSetMonitoringBaseResponse(f *testing.F) {
	f.Add(string(types.GenericDeviceModelStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.SetMonitoringBaseResponse()

			var failing []string

			statusItem := types.GenericDeviceModelStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := setmonitoringbase.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
