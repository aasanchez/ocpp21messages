//go:build !functional && !integration

package notifyderalarm_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/notifyderalarm"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() notifyderalarm.RequestFields {
	return notifyderalarm.RequestFields{
		ControlType:    types.DERControlEnumTypeEnterService,
		GridEventFault: new(types.GridEventFaultEnumTypeCurrentImbalance),
		AlarmEnded:     new(true),
		Timestamp:      testutil.DateTime(),
		ExtraInfo:      new(testutil.String200()),
		CustomData:     new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifyderalarm.RequestFields {
	return notifyderalarm.RequestFields{
		ControlType:    types.DERControlEnumTypeEnterService,
		GridEventFault: nil,
		AlarmEnded:     nil,
		Timestamp:      testutil.DateTime(),
		ExtraInfo:      nil,
		CustomData:     nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifyderalarm.Request,
	want notifyderalarm.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"ControlType",
		message.ControlType(),
		want.ControlType,
	)
	testutil.RequireEqual(
		t,
		"GridEventFault",
		message.GridEventFault(),
		want.GridEventFault,
	)
	testutil.RequireEqual(
		t,
		"AlarmEnded",
		message.AlarmEnded(),
		want.AlarmEnded,
	)
	testutil.RequireEqual(t, "Timestamp", message.Timestamp(), want.Timestamp)
	testutil.RequireEqual(t, "ExtraInfo", message.ExtraInfo(), want.ExtraInfo)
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
	message, err := notifyderalarm.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifyderalarm.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifyderalarm.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.GridEventFault = types.GridEventFaultEnumType("")
	*fields.AlarmEnded = false
	*fields.ExtraInfo = types.String200{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.GridEventFault() = types.GridEventFaultEnumType("")
	*message.AlarmEnded() = false
	*message.ExtraInfo() = types.String200{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifyderalarm.RequestFields)
		field string
		want  error
	}{
		{
			name: "controlType empty",
			edit: func(fields *notifyderalarm.RequestFields) {
				fields.ControlType = ""
			},
			field: "controlType",
			want:  types.ErrEmptyValue,
		},
		{
			name: "controlType not a value",
			edit: func(fields *notifyderalarm.RequestFields) {
				fields.ControlType = bogus
			},
			field: "controlType",
			want:  types.ErrInvalidValue,
		},
		{
			name: "gridEventFault empty",
			edit: func(fields *notifyderalarm.RequestFields) {
				fields.GridEventFault = new(types.GridEventFaultEnumType(""))
			},
			field: "gridEventFault",
			want:  types.ErrEmptyValue,
		},
		{
			name: "gridEventFault not a value",
			edit: func(fields *notifyderalarm.RequestFields) {
				fields.GridEventFault = new(types.GridEventFaultEnumType(bogus))
			},
			field: "gridEventFault",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifyderalarm.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifyderalarm.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() notifyderalarm.ResponseFields {
	return notifyderalarm.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() notifyderalarm.ResponseFields {
	return notifyderalarm.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message notifyderalarm.Response,
	want notifyderalarm.ResponseFields,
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
	message := notifyderalarm.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := notifyderalarm.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := notifyderalarm.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
