//go:build !functional && !integration

package getlog_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getlog"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// retriesBelowRange is a value of retries below range (integer, 0 <= val).
	retriesBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() getlog.RequestFields {
	return getlog.RequestFields{
		LogType:       types.LogEnumTypeDiagnosticsLog,
		RequestId:     testutil.Integer(validInteger),
		Retries:       new(testutil.Integer(validInteger)),
		RetryInterval: new(testutil.Integer(validInteger)),
		Log:           testutil.LogParametersType(),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() getlog.RequestFields {
	return getlog.RequestFields{
		LogType:       types.LogEnumTypeDiagnosticsLog,
		RequestId:     testutil.Integer(validInteger),
		Retries:       nil,
		RetryInterval: nil,
		Log:           testutil.LogParametersType(),
		CustomData:    nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message getlog.Request,
	want getlog.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "LogType", message.LogType(), want.LogType)
	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(t, "Retries", message.Retries(), want.Retries)
	testutil.RequireEqual(
		t,
		"RetryInterval",
		message.RetryInterval(),
		want.RetryInterval,
	)
	testutil.RequireEqual(t, "Log", message.Log(), want.Log)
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
	message, err := getlog.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := getlog.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := getlog.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Retries = types.Integer{}
	*fields.RetryInterval = types.Integer{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Retries() = types.Integer{}
	*message.RetryInterval() = types.Integer{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getlog.RequestFields)
		field string
		want  error
	}{
		{
			name: "logType empty",
			edit: func(fields *getlog.RequestFields) {
				fields.LogType = ""
			},
			field: "logType",
			want:  types.ErrEmptyValue,
		},
		{
			name: "logType not a value",
			edit: func(fields *getlog.RequestFields) {
				fields.LogType = bogus
			},
			field: "logType",
			want:  types.ErrInvalidValue,
		},
		{
			name: "retries below range",
			edit: func(fields *getlog.RequestFields) {
				fields.Retries = new(testutil.Integer(retriesBelowRange))
			},
			field: "retries",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := getlog.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(t, "NewRequest()", message, getlog.Request{})
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() getlog.ResponseFields {
	return getlog.ResponseFields{
		Status:     types.LogStatusEnumTypeAccepted,
		Filename:   new(testutil.String255()),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() getlog.ResponseFields {
	return getlog.ResponseFields{
		Status:     types.LogStatusEnumTypeAccepted,
		Filename:   nil,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message getlog.Response,
	want getlog.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(t, "Filename", message.Filename(), want.Filename)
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
	message, err := getlog.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := getlog.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := getlog.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Filename = types.String255{}
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Filename() = types.String255{}
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getlog.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *getlog.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *getlog.ResponseFields) {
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

			message, err := getlog.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				getlog.Response{},
			)
		})
	}
}
