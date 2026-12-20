//go:build !functional && !integration

package reportdercontrol_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil/sample"
	"github.com/evcorehq/ocpp21messages/reportdercontrol"
	types "github.com/evcorehq/ocpp21types"
)

// FuzzReportDERControlRequest fuzzes the rules of fixedPFAbsorb, fixedPFInject,
// fixedVar, limitMaxDischarge, freqDroop, enterService, gradient and curve in
// reportdercontrol.NewRequest.
//
//nolint:funlen,revive // One block for each rule of the message.
func FuzzReportDERControlRequest(f *testing.F) {
	const (
		pFAbsorbTooMany      = 25
		pFAbsorbMaxItems     = 24
		pFInjectTooMany      = 25
		pFInjectMaxItems     = 24
		fixedVarTooMany      = 25
		fixedVarMaxItems     = 24
		maxDischargeTooMany  = 25
		maxDischargeMaxItems = 24
		freqDroopTooMany     = 25
		freqDroopMaxItems    = 24
		enterServiceTooMany  = 25
		enterServiceMaxItems = 24
		gradientTooMany      = 25
		gradientMaxItems     = 24
		curveTooMany         = 25
		curveMaxItems        = 24
	)

	f.Add(
		uint8(seedOneItem),
		uint8(seedOneItem),
		uint8(seedOneItem),
		uint8(seedOneItem),
		uint8(seedOneItem),
		uint8(seedOneItem),
		uint8(seedOneItem),
		uint8(seedOneItem),
	)
	f.Add(
		uint8(pFAbsorbTooMany),
		uint8(pFInjectTooMany),
		uint8(fixedVarTooMany),
		uint8(maxDischargeTooMany),
		uint8(freqDroopTooMany),
		uint8(enterServiceTooMany),
		uint8(gradientTooMany),
		uint8(curveTooMany),
	)

	f.Fuzz(
		func(
			t *testing.T,
			pFAbsorbCount uint8,
			pFInjectCount uint8,
			fixedVarCount uint8,
			maxDischargeCount uint8,
			freqDroopCount uint8,
			enterServiceCount uint8,
			gradientCount uint8,
			curveCount uint8,
		) {
			fields := sample.ReportDERControlRequest()

			var failing []string

			fields.FixedPFAbsorb = slices.Repeat(
				[]types.FixedPFGetType{fields.FixedPFAbsorb[firstItem]},
				int(pFAbsorbCount),
			)
			failing = failIf(
				failing,
				"fixedPFAbsorb",
				int(pFAbsorbCount) > pFAbsorbMaxItems,
			)
			fields.FixedPFInject = slices.Repeat(
				[]types.FixedPFGetType{fields.FixedPFInject[firstItem]},
				int(pFInjectCount),
			)
			failing = failIf(
				failing,
				"fixedPFInject",
				int(pFInjectCount) > pFInjectMaxItems,
			)
			fields.FixedVar = slices.Repeat(
				[]types.FixedVarGetType{fields.FixedVar[firstItem]},
				int(fixedVarCount),
			)
			failing = failIf(
				failing,
				"fixedVar",
				int(fixedVarCount) > fixedVarMaxItems,
			)
			fields.LimitMaxDischarge = slices.Repeat(
				[]types.LimitMaxDischargeGetType{
					fields.LimitMaxDischarge[firstItem],
				},
				int(maxDischargeCount),
			)
			failing = failIf(
				failing,
				"limitMaxDischarge",
				int(maxDischargeCount) > maxDischargeMaxItems,
			)
			fields.FreqDroop = slices.Repeat(
				[]types.FreqDroopGetType{fields.FreqDroop[firstItem]},
				int(freqDroopCount),
			)
			failing = failIf(
				failing,
				"freqDroop",
				int(freqDroopCount) > freqDroopMaxItems,
			)
			fields.EnterService = slices.Repeat(
				[]types.EnterServiceGetType{fields.EnterService[firstItem]},
				int(enterServiceCount),
			)
			failing = failIf(
				failing,
				"enterService",
				int(enterServiceCount) > enterServiceMaxItems,
			)
			fields.Gradient = slices.Repeat(
				[]types.GradientGetType{fields.Gradient[firstItem]},
				int(gradientCount),
			)
			failing = failIf(
				failing,
				"gradient",
				int(gradientCount) > gradientMaxItems,
			)
			fields.Curve = slices.Repeat(
				[]types.DERCurveGetType{fields.Curve[firstItem]},
				int(curveCount),
			)
			failing = failIf(failing, "curve", int(curveCount) > curveMaxItems)

			_, err := reportdercontrol.NewRequest(fields)
			requireFailing(t, err, failing)
		},
	)
}

const (
	// seedOneItem is a list with one item.
	seedOneItem = 1
	// firstItem is the index of the first item of a list.
	firstItem = 0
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
