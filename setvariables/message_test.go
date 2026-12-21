//go:build !functional && !integration

package setvariables_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/setvariables"
	types "github.com/evcorehq/ocpp21types"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() setvariables.RequestFields {
	return setvariables.RequestFields{
		SetVariableData: []types.SetVariableDataType{
			testutil.SetVariableDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() setvariables.RequestFields {
	return setvariables.RequestFields{
		SetVariableData: []types.SetVariableDataType{
			testutil.SetVariableDataType(),
		},
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message setvariables.Request,
	want setvariables.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"SetVariableData",
		message.SetVariableData(),
		want.SetVariableData,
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
	message, err := setvariables.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := setvariables.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := setvariables.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.SetVariableData)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.SetVariableData())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*setvariables.RequestFields)
		field string
		want  error
	}{
		{
			name: "setVariableData empty",
			edit: func(fields *setvariables.RequestFields) {
				fields.SetVariableData = nil
			},
			field: "setVariableData",
			want:  types.ErrEmptyValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := setvariables.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				setvariables.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() setvariables.ResponseFields {
	return setvariables.ResponseFields{
		SetVariableResult: []types.SetVariableResultType{
			testutil.SetVariableResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() setvariables.ResponseFields {
	return setvariables.ResponseFields{
		SetVariableResult: []types.SetVariableResultType{
			testutil.SetVariableResultType(),
		},
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message setvariables.Response,
	want setvariables.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"SetVariableResult",
		message.SetVariableResult(),
		want.SetVariableResult,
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
	message, err := setvariables.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := setvariables.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := setvariables.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.SetVariableResult)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.SetVariableResult())
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*setvariables.ResponseFields)
		field string
		want  error
	}{
		{
			name: "setVariableResult empty",
			edit: func(fields *setvariables.ResponseFields) {
				fields.SetVariableResult = nil
			},
			field: "setVariableResult",
			want:  types.ErrEmptyValue,
		},
		{
			name: "setVariableResult zero value",
			edit: func(fields *setvariables.ResponseFields) {
				clear(fields.SetVariableResult)
			},
			field: "setVariableResult[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := setvariables.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				setvariables.Response{},
			)
		})
	}
}
