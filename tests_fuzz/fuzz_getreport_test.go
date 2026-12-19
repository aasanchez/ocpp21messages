//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/getreport"
	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	types "github.com/aasanchez/ocpp21types"
)

// FuzzGetReportRequest fuzzes the rules of componentCriteria in
// getreport.NewRequest.
func FuzzGetReportRequest(f *testing.F) {
	const (
		componentCriteriaTooMany  = 5
		componentCriteriaMaxItems = 4
	)

	f.Add(string(types.ComponentCriterionEnumTypeActive), uint8(seedOneItem))
	f.Add(seedBogus, uint8(componentCriteriaTooMany))

	f.Fuzz(
		func(
			t *testing.T,
			componentCriteria string,
			componentCriteriaCount uint8,
		) {
			fields := sample.GetReportRequest()

			var failing []string

			componentCriteriaItem := types.ComponentCriterionEnumType(
				componentCriteria,
			)
			componentCriteriaBad := !componentCriteriaItem.IsValid()
			fields.ComponentCriteria = slices.Repeat(
				[]types.ComponentCriterionEnumType{componentCriteriaItem},
				int(componentCriteriaCount),
			)
			failing = failIf(
				failing,
				"componentCriteria",
				int(componentCriteriaCount) > componentCriteriaMaxItems,
			)
			failing = failIf(
				failing,
				"componentCriteria",
				componentCriteriaBad && componentCriteriaCount > seedNoItems,
			)

			_, err := getreport.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

// FuzzGetReportResponse fuzzes the rules of status in getreport.NewResponse.
func FuzzGetReportResponse(f *testing.F) {
	f.Add(string(types.GenericDeviceModelStatusEnumTypeAccepted))
	f.Add(seedBogus)

	f.Fuzz(
		func(
			t *testing.T,
			status string,
		) {
			fields := sample.GetReportResponse()

			var failing []string

			statusItem := types.GenericDeviceModelStatusEnumType(status)
			statusBad := !statusItem.IsValid()
			fields.Status = statusItem
			failing = failIf(failing, "status", statusBad)

			_, err := getreport.NewResponse(fields)
			requireFailing(t, err, failing)
		},
	)
}
