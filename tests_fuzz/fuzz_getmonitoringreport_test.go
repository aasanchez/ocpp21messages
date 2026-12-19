//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/getmonitoringreport"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzGetMonitoringReportRequest fuzzes the rules of monitoringCriteria in
// getmonitoringreport.NewRequest.
func FuzzGetMonitoringReportRequest(f *testing.F) {
	const (
		monitoringCriteriaTooMany  = 4
		monitoringCriteriaMaxItems = 3
	)

	f.Add(
		string(types.MonitoringCriterionEnumTypeThresholdMonitoring),
		uint8(seedOneItem),
	)
	f.Add(seedBogus, uint8(monitoringCriteriaTooMany))

	f.Fuzz(
		func(
			t *testing.T,
			monitoringCriteria string,
			monitoringCriteriaCount uint8,
		) {
			fields := sample.GetMonitoringReportRequest()

			var failing []string

			monitoringCriteriaItem := types.MonitoringCriterionEnumType(
				monitoringCriteria,
			)
			monitoringCriteriaBad := !monitoringCriteriaItem.IsValid()
			fields.MonitoringCriteria = slices.Repeat(
				[]types.MonitoringCriterionEnumType{monitoringCriteriaItem},
				int(monitoringCriteriaCount),
			)
			failing = failIf(
				failing,
				"monitoringCriteria",
				int(monitoringCriteriaCount) > monitoringCriteriaMaxItems,
			)
			failing = failIf(
				failing,
				"monitoringCriteria",
				monitoringCriteriaBad && monitoringCriteriaCount > seedNoItems,
			)

			_, err := getmonitoringreport.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetMonitoringReportResponse fuzzes the rules of status in
// getmonitoringreport.NewResponse.
func FuzzGetMonitoringReportResponse(f *testing.F) {
	f.Add(string(types.GenericDeviceModelStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetMonitoringReportResponse()

			var failing []string

			statusItem := types.GenericDeviceModelStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getmonitoringreport.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
