//go:build !functional && !integration

package setmonitoringlevel_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/setmonitoringlevel"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// severityBelowRange is a value of severity below range (integer, 0 <=
	// val).
	severityBelowRange = -1
	// severityLowest is the lowest severity level, the top of the range.
	severityLowest = 9
	// severityAboveRange is a value of severity above the range 0-9.
	severityAboveRange = 10
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() setmonitoringlevel.RequestFields {
	return setmonitoringlevel.RequestFields{
		Severity:   testutil.Integer(validInteger),
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() setmonitoringlevel.RequestFields {
	return setmonitoringlevel.RequestFields{
		Severity:   testutil.Integer(validInteger),
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message setmonitoringlevel.Request,
	want setmonitoringlevel.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Severity", message.Severity(), want.Severity)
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
	message, err := setmonitoringlevel.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := setmonitoringlevel.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := setmonitoringlevel.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*setmonitoringlevel.RequestFields)
		field string
		want  error
	}{
		{
			name: "severity below range",
			edit: func(fields *setmonitoringlevel.RequestFields) {
				fields.Severity = testutil.Integer(severityBelowRange)
			},
			field: "severity",
			want:  types.ErrInvalidValue,
		},
		{
			name: "severity above range",
			edit: func(fields *setmonitoringlevel.RequestFields) {
				fields.Severity = testutil.Integer(severityAboveRange)
			},
			field: "severity",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := setmonitoringlevel.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				setmonitoringlevel.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() setmonitoringlevel.ResponseFields {
	return setmonitoringlevel.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() setmonitoringlevel.ResponseFields {
	return setmonitoringlevel.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message setmonitoringlevel.Response,
	want setmonitoringlevel.ResponseFields,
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
	message, err := setmonitoringlevel.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := setmonitoringlevel.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := setmonitoringlevel.NewResponse(fields)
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
		edit  func(*setmonitoringlevel.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *setmonitoringlevel.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *setmonitoringlevel.ResponseFields) {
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

			message, err := setmonitoringlevel.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				setmonitoringlevel.Response{},
			)
		})
	}
}

func TestNewRequest_LowestSeverity(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	fields.Severity = testutil.Integer(severityLowest)

	message, err := setmonitoringlevel.NewRequest(fields)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, "Severity", message.Severity(), fields.Severity)
}
