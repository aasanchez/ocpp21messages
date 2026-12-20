//go:build !functional && !integration

package getmonitoringreport_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/getmonitoringreport"
	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	types "github.com/evcorehq/ocpp21types"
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

const (
	// seedBogus is not a value of any enumeration.
	seedBogus = "Bogus"
	// seedOneItem is a list with one item.
	seedOneItem = 1
	// seedNoItems is an empty list.
	seedNoItems = 0
)

// failIf returns failing with field added when broken is true.
//
//nolint:revive // broken is the result of a rule, not a mode.
func failIf(failing []string, field string, broken bool) []string {
	if broken && !slices.Contains(failing, field) {
		return append(failing, field)
	}

	return failing
}

// requireFailing fails the test unless err is nil when failing is nil,
// and otherwise holds a [*types.ValidationError] for each field of failing
// and none for another field.
func requireFailing(t *testing.T, err error, failing []string) {
	t.Helper()

	if failing == nil {
		if err != nil {
			t.Fatalf("error = %v, want nil", err)
		}

		return
	}

	seen := failingSeen(t, err, failing)

	for _, field := range failing {
		if !seen[field] {
			t.Fatalf("error = %v, want an error for %q", err, field)
		}
	}
}

// failingSeen returns the fields of failing that err has an error for,
// and fails the test for an error of another field.
func failingSeen(t *testing.T, err error, failing []string) map[string]bool {
	t.Helper()

	seen := map[string]bool{}

	for _, validationErr := range types.ValidationErrors(err) {
		field := owner(validationErr.Field, failing)
		if field == "" {
			t.Fatalf("Field = %q, want one of %q", validationErr.Field, failing)
		}

		seen[field] = true
	}

	return seen
}

// owner returns the field of failing that path is, or is inside, and ""
// when there is none.
func owner(path string, failing []string) string {
	for _, field := range failing {
		if path == field ||
			strings.HasPrefix(path, field+".") ||
			strings.HasPrefix(path, field+"[") {
			return field
		}
	}

	return ""
}
