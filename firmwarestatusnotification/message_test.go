//go:build !functional && !integration

package firmwarestatusnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/firmwarestatusnotification"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() firmwarestatusnotification.RequestFields {
	return firmwarestatusnotification.RequestFields{
		Status:     types.FirmwareStatusEnumTypeDownloaded,
		RequestId:  new(testutil.Integer(validInteger)),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() firmwarestatusnotification.RequestFields {
	return firmwarestatusnotification.RequestFields{
		Status:     types.FirmwareStatusEnumTypeDownloaded,
		RequestId:  nil,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message firmwarestatusnotification.Request,
	want firmwarestatusnotification.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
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
	message, err := firmwarestatusnotification.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := firmwarestatusnotification.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := firmwarestatusnotification.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.RequestId = types.Integer{}
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.RequestId() = types.Integer{}
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*firmwarestatusnotification.RequestFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *firmwarestatusnotification.RequestFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *firmwarestatusnotification.RequestFields) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := firmwarestatusnotification.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				firmwarestatusnotification.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() firmwarestatusnotification.ResponseFields {
	return firmwarestatusnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() firmwarestatusnotification.ResponseFields {
	return firmwarestatusnotification.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message firmwarestatusnotification.Response,
	want firmwarestatusnotification.ResponseFields,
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
	message := firmwarestatusnotification.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := firmwarestatusnotification.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := firmwarestatusnotification.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
