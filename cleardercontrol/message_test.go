//go:build !functional && !integration

package cleardercontrol_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/cleardercontrol"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() cleardercontrol.RequestFields {
	return cleardercontrol.RequestFields{
		IsDefault:   true,
		ControlType: new(types.DERControlEnumTypeEnterService),
		ControlId:   new(testutil.Identifier36()),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() cleardercontrol.RequestFields {
	return cleardercontrol.RequestFields{
		IsDefault:   true,
		ControlType: nil,
		ControlId:   nil,
		CustomData:  nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message cleardercontrol.Request,
	want cleardercontrol.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "IsDefault", message.IsDefault(), want.IsDefault)
	testutil.RequireEqual(
		t,
		"ControlType",
		message.ControlType(),
		want.ControlType,
	)
	testutil.RequireEqual(t, "ControlId", message.ControlId(), want.ControlId)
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
	message, err := cleardercontrol.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := cleardercontrol.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := cleardercontrol.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.ControlType = types.DERControlEnumType("")
	*fields.ControlId = types.IdentifierString36{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.ControlType() = types.DERControlEnumType("")
	*message.ControlId() = types.IdentifierString36{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*cleardercontrol.RequestFields)
		field string
		want  error
	}{
		{
			name: "controlType empty",
			edit: func(fields *cleardercontrol.RequestFields) {
				fields.ControlType = new(types.DERControlEnumType(""))
			},
			field: "controlType",
			want:  types.ErrEmptyValue,
		},
		{
			name: "controlType not a value",
			edit: func(fields *cleardercontrol.RequestFields) {
				fields.ControlType = new(types.DERControlEnumType(bogus))
			},
			field: "controlType",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := cleardercontrol.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				cleardercontrol.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() cleardercontrol.ResponseFields {
	return cleardercontrol.ResponseFields{
		Status:     types.DERControlStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() cleardercontrol.ResponseFields {
	return cleardercontrol.ResponseFields{
		Status:     types.DERControlStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message cleardercontrol.Response,
	want cleardercontrol.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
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
	message, err := cleardercontrol.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := cleardercontrol.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := cleardercontrol.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*cleardercontrol.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *cleardercontrol.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *cleardercontrol.ResponseFields) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := cleardercontrol.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				cleardercontrol.Response{},
			)
		})
	}
}
