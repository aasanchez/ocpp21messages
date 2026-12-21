//go:build !functional && !integration

package publishfirmware_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/publishfirmware"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// retriesBelowRange is a value of retries below range (integer, 0 <= val).
	retriesBelowRange = -1
	// requestIdBelowRange is a value of requestId below range (integer, 0 <=
	// val).
	requestIdBelowRange = -1
	// retryIntervalBelowRange is a value of retryInterval below range (integer,
	// 0 <= val).
	retryIntervalBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() publishfirmware.RequestFields {
	return publishfirmware.RequestFields{
		Location:      testutil.String2000(),
		Retries:       new(testutil.Integer(validInteger)),
		Checksum:      testutil.Identifier32(),
		RequestId:     testutil.Integer(validInteger),
		RetryInterval: new(testutil.Integer(validInteger)),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() publishfirmware.RequestFields {
	return publishfirmware.RequestFields{
		Location:      testutil.String2000(),
		Retries:       nil,
		Checksum:      testutil.Identifier32(),
		RequestId:     testutil.Integer(validInteger),
		RetryInterval: nil,
		CustomData:    nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message publishfirmware.Request,
	want publishfirmware.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Location", message.Location(), want.Location)
	testutil.RequireEqual(t, "Retries", message.Retries(), want.Retries)
	testutil.RequireEqual(t, "Checksum", message.Checksum(), want.Checksum)
	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(
		t,
		"RetryInterval",
		message.RetryInterval(),
		want.RetryInterval,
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
	message, err := publishfirmware.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := publishfirmware.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := publishfirmware.NewRequest(fields)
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
		edit  func(*publishfirmware.RequestFields)
		field string
		want  error
	}{
		{
			name: "retries below range",
			edit: func(fields *publishfirmware.RequestFields) {
				fields.Retries = new(testutil.Integer(retriesBelowRange))
			},
			field: "retries",
			want:  types.ErrInvalidValue,
		},
		{
			name: "requestId below range",
			edit: func(fields *publishfirmware.RequestFields) {
				fields.RequestId = testutil.Integer(requestIdBelowRange)
			},
			field: "requestId",
			want:  types.ErrInvalidValue,
		},
		{
			name: "retryInterval below range",
			edit: func(fields *publishfirmware.RequestFields) {
				fields.RetryInterval = new(
					testutil.Integer(retryIntervalBelowRange),
				)
			},
			field: "retryInterval",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := publishfirmware.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				publishfirmware.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() publishfirmware.ResponseFields {
	return publishfirmware.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() publishfirmware.ResponseFields {
	return publishfirmware.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message publishfirmware.Response,
	want publishfirmware.ResponseFields,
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
	message, err := publishfirmware.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := publishfirmware.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := publishfirmware.NewResponse(fields)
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
		edit  func(*publishfirmware.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *publishfirmware.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *publishfirmware.ResponseFields) {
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

			message, err := publishfirmware.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				publishfirmware.Response{},
			)
		})
	}
}
