//go:build !functional && !integration

package pulldynamicscheduleupdate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate"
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
func requestAllFields() pulldynamicscheduleupdate.RequestFields {
	return pulldynamicscheduleupdate.RequestFields{
		ChargingProfileId: testutil.Integer(validInteger),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() pulldynamicscheduleupdate.RequestFields {
	return pulldynamicscheduleupdate.RequestFields{
		ChargingProfileId: testutil.Integer(validInteger),
		CustomData:        nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message pulldynamicscheduleupdate.Request,
	want pulldynamicscheduleupdate.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"ChargingProfileId",
		message.ChargingProfileId(),
		want.ChargingProfileId,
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
	message := pulldynamicscheduleupdate.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message := pulldynamicscheduleupdate.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message := pulldynamicscheduleupdate.NewRequest(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() pulldynamicscheduleupdate.ResponseFields {
	return pulldynamicscheduleupdate.ResponseFields{
		Status:         types.ChargingProfileStatusEnumTypeAccepted,
		ScheduleUpdate: new(testutil.ChargingScheduleUpdateType()),
		StatusInfo:     new(testutil.StatusInfoType()),
		CustomData:     new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() pulldynamicscheduleupdate.ResponseFields {
	return pulldynamicscheduleupdate.ResponseFields{
		Status:         types.ChargingProfileStatusEnumTypeAccepted,
		ScheduleUpdate: nil,
		StatusInfo:     nil,
		CustomData:     nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message pulldynamicscheduleupdate.Response,
	want pulldynamicscheduleupdate.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(
		t,
		"ScheduleUpdate",
		message.ScheduleUpdate(),
		want.ScheduleUpdate,
	)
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
	message, err := pulldynamicscheduleupdate.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := pulldynamicscheduleupdate.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := pulldynamicscheduleupdate.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.ScheduleUpdate = types.ChargingScheduleUpdateType{}
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.ScheduleUpdate() = types.ChargingScheduleUpdateType{}
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*pulldynamicscheduleupdate.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *pulldynamicscheduleupdate.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *pulldynamicscheduleupdate.ResponseFields) {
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

			message, err := pulldynamicscheduleupdate.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				pulldynamicscheduleupdate.Response{},
			)
		})
	}
}
