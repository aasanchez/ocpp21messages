//go:build !functional && !integration

package setdercontrol_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/setdercontrol"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// supersededIDsTooMany is one item more than the maximum of supersededIds
	// (0..24).
	supersededIDsTooMany = 25
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() setdercontrol.RequestFields {
	return setdercontrol.RequestFields{
		IsDefault:         true,
		ControlId:         testutil.Identifier36(),
		ControlType:       types.DERControlEnumTypeEnterService,
		Curve:             new(testutil.DERCurveType()),
		FixedPFAbsorb:     new(testutil.FixedPFType()),
		FixedPFInject:     new(testutil.FixedPFType()),
		FixedVar:          new(testutil.FixedVarType()),
		LimitMaxDischarge: new(testutil.LimitMaxDischargeType()),
		FreqDroop:         new(testutil.FreqDroopType()),
		EnterService:      new(testutil.EnterServiceType()),
		Gradient:          new(testutil.GradientType()),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() setdercontrol.RequestFields {
	return setdercontrol.RequestFields{
		IsDefault:         true,
		ControlId:         testutil.Identifier36(),
		ControlType:       types.DERControlEnumTypeEnterService,
		Curve:             nil,
		FixedPFAbsorb:     nil,
		FixedPFInject:     nil,
		FixedVar:          nil,
		LimitMaxDischarge: nil,
		FreqDroop:         nil,
		EnterService:      nil,
		Gradient:          nil,
		CustomData:        nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message setdercontrol.Request,
	want setdercontrol.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "IsDefault", message.IsDefault(), want.IsDefault)
	testutil.RequireEqual(t, "ControlId", message.ControlId(), want.ControlId)
	testutil.RequireEqual(
		t,
		"ControlType",
		message.ControlType(),
		want.ControlType,
	)
	testutil.RequireEqual(t, "Curve", message.Curve(), want.Curve)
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
	message, err := setdercontrol.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := setdercontrol.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := setdercontrol.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Curve = types.DERCurveType{}
	*fields.FixedPFAbsorb = types.FixedPFType{}
	*fields.FixedPFInject = types.FixedPFType{}
	*fields.FixedVar = types.FixedVarType{}
	*fields.LimitMaxDischarge = types.LimitMaxDischargeType{}
	*fields.FreqDroop = types.FreqDroopType{}
	*fields.EnterService = types.EnterServiceType{}
	*fields.Gradient = types.GradientType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Curve() = types.DERCurveType{}
	*message.FixedPFAbsorb() = types.FixedPFType{}
	*message.FixedPFInject() = types.FixedPFType{}
	*message.FixedVar() = types.FixedVarType{}
	*message.LimitMaxDischarge() = types.LimitMaxDischargeType{}
	*message.FreqDroop() = types.FreqDroopType{}
	*message.EnterService() = types.EnterServiceType{}
	*message.Gradient() = types.GradientType{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*setdercontrol.RequestFields)
		field string
		want  error
	}{
		{
			name: "controlType empty",
			edit: func(fields *setdercontrol.RequestFields) {
				fields.ControlType = ""
			},
			field: "controlType",
			want:  types.ErrEmptyValue,
		},
		{
			name: "controlType not a value",
			edit: func(fields *setdercontrol.RequestFields) {
				fields.ControlType = bogus
			},
			field: "controlType",
			want:  types.ErrInvalidValue,
		},
		{
			name: "curve zero value",
			edit: func(fields *setdercontrol.RequestFields) {
				fields.Curve = new(types.DERCurveType{})
			},
			field: "curve",
			want:  nil,
		},
		{
			name: "fixedVar zero value",
			edit: func(fields *setdercontrol.RequestFields) {
				fields.FixedVar = new(types.FixedVarType{})
			},
			field: "fixedVar",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := setdercontrol.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				setdercontrol.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() setdercontrol.ResponseFields {
	return setdercontrol.ResponseFields{
		Status:        types.DERControlStatusEnumTypeAccepted,
		SupersededIds: []types.IdentifierString36{testutil.Identifier36()},
		StatusInfo:    new(testutil.StatusInfoType()),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() setdercontrol.ResponseFields {
	return setdercontrol.ResponseFields{
		Status:        types.DERControlStatusEnumTypeAccepted,
		SupersededIds: nil,
		StatusInfo:    nil,
		CustomData:    nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message setdercontrol.Response,
	want setdercontrol.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(
		t,
		"SupersededIds",
		message.SupersededIds(),
		want.SupersededIds,
	)
	testutil.RequireEqual(
		t,
		"StatusInfo",
		message.StatusInfo(),
		want.StatusInfo,
	)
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
	message, err := setdercontrol.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := setdercontrol.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := setdercontrol.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.SupersededIds)
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.SupersededIds())
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*setdercontrol.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *setdercontrol.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *setdercontrol.ResponseFields) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
		{
			name: "supersededIds too many items",
			edit: func(fields *setdercontrol.ResponseFields) {
				fields.SupersededIds = slices.Repeat(
					fields.SupersededIds,
					supersededIDsTooMany,
				)
			},
			field: "supersededIds",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := setdercontrol.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				setdercontrol.Response{},
			)
		})
	}
}
