//go:build !functional && !integration

package publishfirmwarestatusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// requestIdBelowRange is a value of requestId below range (integer, 0 <=
	// val).
	requestIdBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() publishfirmwarestatusnotification.RequestFields {
	return publishfirmwarestatusnotification.RequestFields{
		Status:     types.PublishFirmwareStatusEnumTypeIdle,
		Location:   []types.String2000{testutil.String2000()},
		RequestId:  new(testutil.Integer(validInteger)),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() publishfirmwarestatusnotification.RequestFields {
	return publishfirmwarestatusnotification.RequestFields{
		Status:     types.PublishFirmwareStatusEnumTypeIdle,
		Location:   nil,
		RequestId:  nil,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message publishfirmwarestatusnotification.Request,
	want publishfirmwarestatusnotification.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(t, "Location", message.Location(), want.Location)
	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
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

func TestNewRequest_AllFields(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := publishfirmwarestatusnotification.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := publishfirmwarestatusnotification.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := publishfirmwarestatusnotification.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.Location)
	*fields.RequestId = types.Integer{}
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.Location())
	*message.RequestId() = types.Integer{}
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*publishfirmwarestatusnotification.RequestFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(
				fields *publishfirmwarestatusnotification.RequestFields,
			) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(
				fields *publishfirmwarestatusnotification.RequestFields,
			) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
		{
			name: "requestId below range",
			edit: func(
				fields *publishfirmwarestatusnotification.RequestFields,
			) {
				fields.RequestId = new(testutil.Integer(requestIdBelowRange))
			},
			field: "requestId",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := publishfirmwarestatusnotification.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				publishfirmwarestatusnotification.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() publishfirmwarestatusnotification.ResponseFields {
	return publishfirmwarestatusnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() publishfirmwarestatusnotification.ResponseFields {
	return publishfirmwarestatusnotification.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message publishfirmwarestatusnotification.Response,
	want publishfirmwarestatusnotification.ResponseFields,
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
	message := publishfirmwarestatusnotification.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := publishfirmwarestatusnotification.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := publishfirmwarestatusnotification.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
