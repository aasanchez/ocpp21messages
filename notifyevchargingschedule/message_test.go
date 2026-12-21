//go:build !functional && !integration

package notifyevchargingschedule_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/notifyevchargingschedule"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// evseIdBelowRange is a value of evseId below range (integer, 1 <= val).
	evseIdBelowRange = 0
	// selectedChargingScheduleIdBelowRange is a value of
	// selectedChargingScheduleId below range (integer, 0 <= val).
	selectedChargingScheduleIdBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() notifyevchargingschedule.RequestFields {
	return notifyevchargingschedule.RequestFields{
		TimeBase:                   testutil.DateTime(),
		EvseId:                     testutil.Integer(validInteger),
		SelectedChargingScheduleId: new(testutil.Integer(validInteger)),
		PowerToleranceAcceptance:   new(true),
		ChargingSchedule:           testutil.ChargingScheduleType(),
		CustomData:                 new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifyevchargingschedule.RequestFields {
	return notifyevchargingschedule.RequestFields{
		TimeBase:                   testutil.DateTime(),
		EvseId:                     testutil.Integer(validInteger),
		SelectedChargingScheduleId: nil,
		PowerToleranceAcceptance:   nil,
		ChargingSchedule:           testutil.ChargingScheduleType(),
		CustomData:                 nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifyevchargingschedule.Request,
	want notifyevchargingschedule.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "TimeBase", message.TimeBase(), want.TimeBase)
	testutil.RequireEqual(t, "EvseId", message.EvseId(), want.EvseId)
	testutil.RequireEqual(
		t,
		"SelectedChargingScheduleId",
		message.SelectedChargingScheduleId(),
		want.SelectedChargingScheduleId,
	)
	testutil.RequireEqual(
		t,
		"PowerToleranceAcceptance",
		message.PowerToleranceAcceptance(),
		want.PowerToleranceAcceptance,
	)
	testutil.RequireEqual(
		t,
		"ChargingSchedule",
		message.ChargingSchedule(),
		want.ChargingSchedule,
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
	message, err := notifyevchargingschedule.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifyevchargingschedule.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifyevchargingschedule.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.SelectedChargingScheduleId = types.Integer{}
	*fields.PowerToleranceAcceptance = false
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.SelectedChargingScheduleId() = types.Integer{}
	*message.PowerToleranceAcceptance() = false
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifyevchargingschedule.RequestFields)
		field string
		want  error
	}{
		{
			name: "evseId below range",
			edit: func(fields *notifyevchargingschedule.RequestFields) {
				fields.EvseId = testutil.Integer(evseIdBelowRange)
			},
			field: "evseId",
			want:  types.ErrInvalidValue,
		},
		{
			name: "selectedChargingScheduleId below range",
			edit: func(fields *notifyevchargingschedule.RequestFields) {
				fields.SelectedChargingScheduleId = new(
					testutil.Integer(selectedChargingScheduleIdBelowRange),
				)
			},
			field: "selectedChargingScheduleId",
			want:  types.ErrInvalidValue,
		},
		{
			name: "chargingSchedule zero value",
			edit: func(fields *notifyevchargingschedule.RequestFields) {
				fields.ChargingSchedule = types.ChargingScheduleType{}
			},
			field: "chargingSchedule",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifyevchargingschedule.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifyevchargingschedule.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() notifyevchargingschedule.ResponseFields {
	return notifyevchargingschedule.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() notifyevchargingschedule.ResponseFields {
	return notifyevchargingschedule.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message notifyevchargingschedule.Response,
	want notifyevchargingschedule.ResponseFields,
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
	message, err := notifyevchargingschedule.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := notifyevchargingschedule.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := notifyevchargingschedule.NewResponse(fields)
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
		edit  func(*notifyevchargingschedule.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *notifyevchargingschedule.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *notifyevchargingschedule.ResponseFields) {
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

			message, err := notifyevchargingschedule.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				notifyevchargingschedule.Response{},
			)
		})
	}
}
