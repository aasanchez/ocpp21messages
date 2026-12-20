//go:build !functional && !integration

package getcompositeschedule_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getcompositeschedule"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// evseIdBelowRange is a value of evseId below range (integer, 0 <= val).
	evseIdBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() getcompositeschedule.RequestFields {
	return getcompositeschedule.RequestFields{
		Duration:         testutil.Integer(validInteger),
		ChargingRateUnit: new(types.ChargingRateUnitEnumTypeW),
		EvseId:           testutil.Integer(validInteger),
		CustomData:       new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() getcompositeschedule.RequestFields {
	return getcompositeschedule.RequestFields{
		Duration:         testutil.Integer(validInteger),
		ChargingRateUnit: nil,
		EvseId:           testutil.Integer(validInteger),
		CustomData:       nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message getcompositeschedule.Request,
	want getcompositeschedule.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Duration", message.Duration(), want.Duration)
	testutil.RequireEqual(
		t,
		"ChargingRateUnit",
		message.ChargingRateUnit(),
		want.ChargingRateUnit,
	)
	testutil.RequireEqual(t, "EvseId", message.EvseId(), want.EvseId)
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
	message, err := getcompositeschedule.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := getcompositeschedule.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := getcompositeschedule.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.ChargingRateUnit = types.ChargingRateUnitEnumType("")
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.ChargingRateUnit() = types.ChargingRateUnitEnumType("")
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getcompositeschedule.RequestFields)
		field string
		want  error
	}{
		{
			name: "chargingRateUnit empty",
			edit: func(fields *getcompositeschedule.RequestFields) {
				fields.ChargingRateUnit = new(
					types.ChargingRateUnitEnumType(""),
				)
			},
			field: "chargingRateUnit",
			want:  types.ErrEmptyValue,
		},
		{
			name: "chargingRateUnit not a value",
			edit: func(fields *getcompositeschedule.RequestFields) {
				fields.ChargingRateUnit = new(
					types.ChargingRateUnitEnumType(bogus),
				)
			},
			field: "chargingRateUnit",
			want:  types.ErrInvalidValue,
		},
		{
			name: "evseId below range",
			edit: func(fields *getcompositeschedule.RequestFields) {
				fields.EvseId = testutil.Integer(evseIdBelowRange)
			},
			field: "evseId",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := getcompositeschedule.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				getcompositeschedule.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() getcompositeschedule.ResponseFields {
	return getcompositeschedule.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		Schedule:   new(testutil.CompositeScheduleType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() getcompositeschedule.ResponseFields {
	return getcompositeschedule.ResponseFields{
		Status:     types.GenericStatusEnumTypeRejected,
		StatusInfo: nil,
		Schedule:   nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message getcompositeschedule.Response,
	want getcompositeschedule.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(
		t,
		"StatusInfo",
		message.StatusInfo(),
		want.StatusInfo,
	)
	testutil.RequireEqual(t, "Schedule", message.Schedule(), want.Schedule)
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
	message, err := getcompositeschedule.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := getcompositeschedule.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := getcompositeschedule.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.Schedule = types.CompositeScheduleType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.StatusInfo() = types.StatusInfoType{}
	*message.Schedule() = types.CompositeScheduleType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getcompositeschedule.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *getcompositeschedule.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *getcompositeschedule.ResponseFields) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
		{
			name: "schedule zero value",
			edit: func(fields *getcompositeschedule.ResponseFields) {
				fields.Schedule = new(types.CompositeScheduleType{})
			},
			field: "schedule",
			want:  nil,
		},
		{
			name: "schedule absent when status Accepted",
			edit: func(fields *getcompositeschedule.ResponseFields) {
				fields.Schedule = nil
			},
			field: "schedule",
			want:  types.ErrEmptyValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := getcompositeschedule.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				getcompositeschedule.Response{},
			)
		})
	}
}
