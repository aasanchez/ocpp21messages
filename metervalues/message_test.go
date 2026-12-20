//go:build !functional && !integration

package metervalues_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/metervalues"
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
func requestAllFields() metervalues.RequestFields {
	return metervalues.RequestFields{
		EvseId:     testutil.Integer(validInteger),
		MeterValue: []types.MeterValueType{testutil.MeterValueType()},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() metervalues.RequestFields {
	return metervalues.RequestFields{
		EvseId:     testutil.Integer(validInteger),
		MeterValue: []types.MeterValueType{testutil.MeterValueType()},
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message metervalues.Request,
	want metervalues.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "EvseId", message.EvseId(), want.EvseId)
	testutil.RequireEqual(
		t,
		"MeterValue",
		message.MeterValue(),
		want.MeterValue,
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
	message, err := metervalues.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := metervalues.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := metervalues.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.MeterValue)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.MeterValue())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*metervalues.RequestFields)
		field string
		want  error
	}{
		{
			name: "evseId below range",
			edit: func(fields *metervalues.RequestFields) {
				fields.EvseId = testutil.Integer(evseIdBelowRange)
			},
			field: "evseId",
			want:  types.ErrInvalidValue,
		},
		{
			name: "meterValue empty",
			edit: func(fields *metervalues.RequestFields) {
				fields.MeterValue = nil
			},
			field: "meterValue",
			want:  types.ErrEmptyValue,
		},
		{
			name: "meterValue zero value",
			edit: func(fields *metervalues.RequestFields) {
				clear(fields.MeterValue)
			},
			field: "meterValue[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := metervalues.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				metervalues.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() metervalues.ResponseFields {
	return metervalues.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() metervalues.ResponseFields {
	return metervalues.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message metervalues.Response,
	want metervalues.ResponseFields,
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
	message := metervalues.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := metervalues.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := metervalues.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
