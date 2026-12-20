//go:build !functional && !integration

package notifycharginglimit_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/notifycharginglimit"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// evseIdBelowRange is a value of evseId below range (integer, 0 <= val).
	evseIdBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() notifycharginglimit.RequestFields {
	return notifycharginglimit.RequestFields{
		EvseId:        new(testutil.Integer(validInteger)),
		ChargingLimit: testutil.ChargingLimitType(),
		ChargingSchedule: []types.ChargingScheduleType{
			testutil.ChargingScheduleType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifycharginglimit.RequestFields {
	return notifycharginglimit.RequestFields{
		EvseId:           nil,
		ChargingLimit:    testutil.ChargingLimitType(),
		ChargingSchedule: nil,
		CustomData:       nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifycharginglimit.Request,
	want notifycharginglimit.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "EvseId", message.EvseId(), want.EvseId)
	testutil.RequireEqual(
		t,
		"ChargingLimit",
		message.ChargingLimit(),
		want.ChargingLimit,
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
	message, err := notifycharginglimit.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifycharginglimit.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifycharginglimit.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.EvseId = types.Integer{}
	clear(fields.ChargingSchedule)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.EvseId() = types.Integer{}
	clear(message.ChargingSchedule())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifycharginglimit.RequestFields)
		field string
		want  error
	}{
		{
			name: "evseId below range",
			edit: func(fields *notifycharginglimit.RequestFields) {
				fields.EvseId = new(testutil.Integer(evseIdBelowRange))
			},
			field: "evseId",
			want:  types.ErrInvalidValue,
		},
		{
			name: "chargingSchedule zero value",
			edit: func(fields *notifycharginglimit.RequestFields) {
				clear(fields.ChargingSchedule)
			},
			field: "chargingSchedule[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifycharginglimit.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifycharginglimit.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() notifycharginglimit.ResponseFields {
	return notifycharginglimit.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() notifycharginglimit.ResponseFields {
	return notifycharginglimit.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message notifycharginglimit.Response,
	want notifycharginglimit.ResponseFields,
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
	message := notifycharginglimit.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := notifycharginglimit.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := notifycharginglimit.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
