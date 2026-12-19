//go:build fuzz

package testsfuzz

import (
	"slices"
	"testing"

	"github.com/aasanchez/ocpp21messages/internal/testutil/sample"
	"github.com/aasanchez/ocpp21messages/reportdercontrol"
	types "github.com/aasanchez/ocpp21types"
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
