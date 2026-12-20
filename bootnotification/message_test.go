//go:build !functional && !integration

package bootnotification_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/bootnotification"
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
func requestAllFields() bootnotification.RequestFields {
	return bootnotification.RequestFields{
		Reason:          types.BootReasonEnumTypeApplicationReset,
		ChargingStation: testutil.ChargingStationType(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() bootnotification.RequestFields {
	return bootnotification.RequestFields{
		Reason:          types.BootReasonEnumTypeApplicationReset,
		ChargingStation: testutil.ChargingStationType(),
		CustomData:      nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message bootnotification.Request,
	want bootnotification.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Reason", message.Reason(), want.Reason)
	testutil.RequireEqual(
		t,
		"ChargingStation",
		message.ChargingStation(),
		want.ChargingStation,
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
	message, err := bootnotification.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := bootnotification.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := bootnotification.NewRequest(fields)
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
		edit  func(*bootnotification.RequestFields)
		field string
		want  error
	}{
		{
			name: "reason empty",
			edit: func(fields *bootnotification.RequestFields) {
				fields.Reason = ""
			},
			field: "reason",
			want:  types.ErrEmptyValue,
		},
		{
			name: "reason not a value",
			edit: func(fields *bootnotification.RequestFields) {
				fields.Reason = bogus
			},
			field: "reason",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := bootnotification.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				bootnotification.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() bootnotification.ResponseFields {
	return bootnotification.ResponseFields{
		CurrentTime: testutil.DateTime(),
		Interval:    testutil.Integer(validInteger),
		Status:      types.RegistrationStatusEnumTypeAccepted,
		StatusInfo:  new(testutil.StatusInfoType()),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() bootnotification.ResponseFields {
	return bootnotification.ResponseFields{
		CurrentTime: testutil.DateTime(),
		Interval:    testutil.Integer(validInteger),
		Status:      types.RegistrationStatusEnumTypeAccepted,
		StatusInfo:  nil,
		CustomData:  nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message bootnotification.Response,
	want bootnotification.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"CurrentTime",
		message.CurrentTime(),
		want.CurrentTime,
	)
	testutil.RequireEqual(t, "Interval", message.Interval(), want.Interval)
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
	message, err := bootnotification.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := bootnotification.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := bootnotification.NewResponse(fields)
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
		edit  func(*bootnotification.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *bootnotification.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *bootnotification.ResponseFields) {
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

			message, err := bootnotification.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				bootnotification.Response{},
			)
		})
	}
}
