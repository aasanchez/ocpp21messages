//go:build !functional && !integration

package reportdercontrol_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/reportdercontrol"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// fixedPFAbsorbTooMany is one item more than the maximum of fixedPFAbsorb
	// (0..24).
	fixedPFAbsorbTooMany = 25
	// fixedPFInjectTooMany is one item more than the maximum of fixedPFInject
	// (0..24).
	fixedPFInjectTooMany = 25
	// fixedVarTooMany is one item more than the maximum of fixedVar (0..24).
	fixedVarTooMany = 25
	// limitMaxDischargeTooMany is one item more than the maximum of
	// limitMaxDischarge (0..24).
	limitMaxDischargeTooMany = 25
	// freqDroopTooMany is one item more than the maximum of freqDroop (0..24).
	freqDroopTooMany = 25
	// enterServiceTooMany is one item more than the maximum of enterService
	// (0..24).
	enterServiceTooMany = 25
	// gradientTooMany is one item more than the maximum of gradient (0..24).
	gradientTooMany = 25
	// curveTooMany is one item more than the maximum of curve (0..24).
	curveTooMany = 25
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() reportdercontrol.RequestFields {
	return reportdercontrol.RequestFields{
		RequestId:     testutil.Integer(validInteger),
		Tbc:           new(true),
		FixedPFAbsorb: []types.FixedPFGetType{testutil.FixedPFGetType()},
		FixedPFInject: []types.FixedPFGetType{testutil.FixedPFGetType()},
		FixedVar:      []types.FixedVarGetType{testutil.FixedVarGetType()},
		LimitMaxDischarge: []types.LimitMaxDischargeGetType{
			testutil.LimitMaxDischargeGetType(),
		},
		FreqDroop: []types.FreqDroopGetType{
			testutil.FreqDroopGetType(),
		},
		EnterService: []types.EnterServiceGetType{
			testutil.EnterServiceGetType(),
		},
		Gradient:   []types.GradientGetType{testutil.GradientGetType()},
		Curve:      []types.DERCurveGetType{testutil.DERCurveGetType()},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() reportdercontrol.RequestFields {
	return reportdercontrol.RequestFields{
		RequestId:         testutil.Integer(validInteger),
		Tbc:               nil,
		FixedPFAbsorb:     nil,
		FixedPFInject:     nil,
		FixedVar:          nil,
		LimitMaxDischarge: nil,
		FreqDroop:         nil,
		EnterService:      nil,
		Gradient:          nil,
		Curve:             nil,
		CustomData:        nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message reportdercontrol.Request,
	want reportdercontrol.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(t, "Tbc", message.Tbc(), want.Tbc)
	testutil.RequireEqual(
		t,
		"FixedPFAbsorb",
		message.FixedPFAbsorb(),
		want.FixedPFAbsorb,
	)
	testutil.RequireEqual(
		t,
		"FixedPFInject",
		message.FixedPFInject(),
		want.FixedPFInject,
	)
	testutil.RequireEqual(t, "FixedVar", message.FixedVar(), want.FixedVar)
	testutil.RequireEqual(
		t,
		"LimitMaxDischarge",
		message.LimitMaxDischarge(),
		want.LimitMaxDischarge,
	)
	testutil.RequireEqual(t, "FreqDroop", message.FreqDroop(), want.FreqDroop)
	testutil.RequireEqual(
		t,
		"EnterService",
		message.EnterService(),
		want.EnterService,
	)
	testutil.RequireEqual(t, "Gradient", message.Gradient(), want.Gradient)
	testutil.RequireEqual(t, "Curve", message.Curve(), want.Curve)
	testutil.RequireEqual(
		t,
		"CustomData",
		message.CustomData(),
		want.CustomData,
	)
}

func TestNewRequest_AllFields(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := reportdercontrol.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := reportdercontrol.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := reportdercontrol.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Tbc = false
	clear(fields.FixedPFAbsorb)
	clear(fields.FixedPFInject)
	clear(fields.FixedVar)
	clear(fields.LimitMaxDischarge)
	clear(fields.FreqDroop)
	clear(fields.EnterService)
	clear(fields.Gradient)
	clear(fields.Curve)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Tbc() = false
	clear(message.FixedPFAbsorb())
	clear(message.FixedPFInject())
	clear(message.FixedVar())
	clear(message.LimitMaxDischarge())
	clear(message.FreqDroop())
	clear(message.EnterService())
	clear(message.Gradient())
	clear(message.Curve())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

//nolint:funlen,revive // A table of test cases.
func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*reportdercontrol.RequestFields)
		field string
		want  error
	}{
		{
			name: "fixedPFAbsorb too many items",
			edit: func(fields *reportdercontrol.RequestFields) {
				fields.FixedPFAbsorb = slices.Repeat(
					fields.FixedPFAbsorb,
					fixedPFAbsorbTooMany,
				)
			},
			field: "fixedPFAbsorb",
			want:  types.ErrInvalidValue,
		},
		{
			name: "fixedPFInject too many items",
			edit: func(fields *reportdercontrol.RequestFields) {
				fields.FixedPFInject = slices.Repeat(
					fields.FixedPFInject,
					fixedPFInjectTooMany,
				)
			},
			field: "fixedPFInject",
			want:  types.ErrInvalidValue,
		},
		{
			name: "fixedVar too many items",
			edit: func(fields *reportdercontrol.RequestFields) {
				fields.FixedVar = slices.Repeat(
					fields.FixedVar,
					fixedVarTooMany,
				)
			},
			field: "fixedVar",
			want:  types.ErrInvalidValue,
		},
		{
			name: "fixedVar zero value",
			edit: func(fields *reportdercontrol.RequestFields) {
				clear(fields.FixedVar)
			},
			field: "fixedVar[0]",
			want:  nil,
		},
		{
			name: "limitMaxDischarge too many items",
			edit: func(fields *reportdercontrol.RequestFields) {
				fields.LimitMaxDischarge = slices.Repeat(
					fields.LimitMaxDischarge,
					limitMaxDischargeTooMany,
				)
			},
			field: "limitMaxDischarge",
			want:  types.ErrInvalidValue,
		},
		{
			name: "freqDroop too many items",
			edit: func(fields *reportdercontrol.RequestFields) {
				fields.FreqDroop = slices.Repeat(
					fields.FreqDroop,
					freqDroopTooMany,
				)
			},
			field: "freqDroop",
			want:  types.ErrInvalidValue,
		},
		{
			name: "enterService too many items",
			edit: func(fields *reportdercontrol.RequestFields) {
				fields.EnterService = slices.Repeat(
					fields.EnterService,
					enterServiceTooMany,
				)
			},
			field: "enterService",
			want:  types.ErrInvalidValue,
		},
		{
			name: "gradient too many items",
			edit: func(fields *reportdercontrol.RequestFields) {
				fields.Gradient = slices.Repeat(
					fields.Gradient,
					gradientTooMany,
				)
			},
			field: "gradient",
			want:  types.ErrInvalidValue,
		},
		{
			name: "curve too many items",
			edit: func(fields *reportdercontrol.RequestFields) {
				fields.Curve = slices.Repeat(fields.Curve, curveTooMany)
			},
			field: "curve",
			want:  types.ErrInvalidValue,
		},
		{
			name: "curve zero value",
			edit: func(fields *reportdercontrol.RequestFields) {
				clear(fields.Curve)
			},
			field: "curve[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := reportdercontrol.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				reportdercontrol.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() reportdercontrol.ResponseFields {
	return reportdercontrol.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() reportdercontrol.ResponseFields {
	return reportdercontrol.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message reportdercontrol.Response,
	want reportdercontrol.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"CustomData",
		message.CustomData(),
		want.CustomData,
	)
}

func TestNewResponse_AllFields(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := reportdercontrol.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := reportdercontrol.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := reportdercontrol.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
