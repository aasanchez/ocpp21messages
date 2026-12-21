//go:build !functional && !integration

package clearvariablemonitoring_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/clearvariablemonitoring"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// idBelowRange is a value of id below range (integer, 0 <= val).
	idBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() clearvariablemonitoring.RequestFields {
	return clearvariablemonitoring.RequestFields{
		Id:         []types.Integer{testutil.Integer(validInteger)},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() clearvariablemonitoring.RequestFields {
	return clearvariablemonitoring.RequestFields{
		Id:         []types.Integer{testutil.Integer(validInteger)},
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message clearvariablemonitoring.Request,
	want clearvariablemonitoring.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Id", message.Id(), want.Id)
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
	message, err := clearvariablemonitoring.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := clearvariablemonitoring.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := clearvariablemonitoring.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.Id)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.Id())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*clearvariablemonitoring.RequestFields)
		field string
		want  error
	}{
		{
			name: "id empty",
			edit: func(fields *clearvariablemonitoring.RequestFields) {
				fields.Id = nil
			},
			field: "id",
			want:  types.ErrEmptyValue,
		},
		{
			name: "id below range",
			edit: func(fields *clearvariablemonitoring.RequestFields) {
				fields.Id = []types.Integer{testutil.Integer(idBelowRange)}
			},
			field: "id[0]",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := clearvariablemonitoring.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				clearvariablemonitoring.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() clearvariablemonitoring.ResponseFields {
	return clearvariablemonitoring.ResponseFields{
		ClearMonitoringResult: []types.ClearMonitoringResultType{
			testutil.ClearMonitoringResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() clearvariablemonitoring.ResponseFields {
	return clearvariablemonitoring.ResponseFields{
		ClearMonitoringResult: []types.ClearMonitoringResultType{
			testutil.ClearMonitoringResultType(),
		},
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message clearvariablemonitoring.Response,
	want clearvariablemonitoring.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"ClearMonitoringResult",
		message.ClearMonitoringResult(),
		want.ClearMonitoringResult,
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
	message, err := clearvariablemonitoring.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := clearvariablemonitoring.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := clearvariablemonitoring.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.ClearMonitoringResult)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.ClearMonitoringResult())
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*clearvariablemonitoring.ResponseFields)
		field string
		want  error
	}{
		{
			name: "clearMonitoringResult empty",
			edit: func(fields *clearvariablemonitoring.ResponseFields) {
				fields.ClearMonitoringResult = nil
			},
			field: "clearMonitoringResult",
			want:  types.ErrEmptyValue,
		},
		{
			name: "clearMonitoringResult zero value",
			edit: func(fields *clearvariablemonitoring.ResponseFields) {
				clear(fields.ClearMonitoringResult)
			},
			field: "clearMonitoringResult[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := clearvariablemonitoring.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				clearvariablemonitoring.Response{},
			)
		})
	}
}
