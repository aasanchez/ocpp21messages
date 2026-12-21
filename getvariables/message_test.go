//go:build !functional && !integration

package getvariables_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getvariables"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() getvariables.RequestFields {
	return getvariables.RequestFields{
		GetVariableData: []types.GetVariableDataType{
			testutil.GetVariableDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() getvariables.RequestFields {
	return getvariables.RequestFields{
		GetVariableData: []types.GetVariableDataType{
			testutil.GetVariableDataType(),
		},
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message getvariables.Request,
	want getvariables.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"GetVariableData",
		message.GetVariableData(),
		want.GetVariableData,
	)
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
	message, err := getvariables.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := getvariables.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := getvariables.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.GetVariableData)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.GetVariableData())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getvariables.RequestFields)
		field string
		want  error
	}{
		{
			name: "getVariableData empty",
			edit: func(fields *getvariables.RequestFields) {
				fields.GetVariableData = nil
			},
			field: "getVariableData",
			want:  types.ErrEmptyValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := getvariables.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				getvariables.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() getvariables.ResponseFields {
	return getvariables.ResponseFields{
		GetVariableResult: []types.GetVariableResultType{
			testutil.GetVariableResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() getvariables.ResponseFields {
	return getvariables.ResponseFields{
		GetVariableResult: []types.GetVariableResultType{
			testutil.GetVariableResultType(),
		},
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message getvariables.Response,
	want getvariables.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"GetVariableResult",
		message.GetVariableResult(),
		want.GetVariableResult,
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
	message, err := getvariables.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := getvariables.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := getvariables.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.GetVariableResult)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.GetVariableResult())
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getvariables.ResponseFields)
		field string
		want  error
	}{
		{
			name: "getVariableResult empty",
			edit: func(fields *getvariables.ResponseFields) {
				fields.GetVariableResult = nil
			},
			field: "getVariableResult",
			want:  types.ErrEmptyValue,
		},
		{
			name: "getVariableResult zero value",
			edit: func(fields *getvariables.ResponseFields) {
				clear(fields.GetVariableResult)
			},
			field: "getVariableResult[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := getvariables.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				getvariables.Response{},
			)
		})
	}
}
