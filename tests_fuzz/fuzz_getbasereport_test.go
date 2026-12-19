//go:build fuzz

package testsfuzz

import (
	"testing"

	"github.com/aasanchez/ocpp21messages/getbasereport"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzGetBaseReportRequest fuzzes the rules of reportBase in
// getbasereport.NewRequest.
func FuzzGetBaseReportRequest(f *testing.F) {
	f.Add(string(types.ReportBaseEnumTypeConfigurationInventory))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			reportBase string,
		) {
			fields := sample.GetBaseReportRequest()

			var failing []string

			reportBaseItem := types.ReportBaseEnumType(reportBase)
			reportBaseBad := !reportBaseItem.IsValid()
			fields.ReportBase = reportBaseItem
			failing = failIf(failing, "reportBase", reportBaseBad)

			_, err := getbasereport.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetBaseReportResponse fuzzes the rules of status in
// getbasereport.NewResponse.
func FuzzGetBaseReportResponse(f *testing.F) {
	f.Add(string(types.GenericDeviceModelStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetBaseReportResponse()

			var failing []string

			statusItem := types.GenericDeviceModelStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getbasereport.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
