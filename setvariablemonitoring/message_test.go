//go:build !functional && !integration

package setvariablemonitoring_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/setvariablemonitoring"
	types "github.com/evcorehq/ocpp21types"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() setvariablemonitoring.RequestFields {
	return setvariablemonitoring.RequestFields{
		SetMonitoringData: []types.SetMonitoringDataType{
			testutil.SetMonitoringDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() setvariablemonitoring.RequestFields {
	return setvariablemonitoring.RequestFields{
		SetMonitoringData: []types.SetMonitoringDataType{
			testutil.SetMonitoringDataType(),
		},
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message setvariablemonitoring.Request,
	want setvariablemonitoring.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"SetMonitoringData",
		message.SetMonitoringData(),
		want.SetMonitoringData,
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
	message, err := setvariablemonitoring.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := setvariablemonitoring.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := setvariablemonitoring.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.SetMonitoringData)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.SetMonitoringData())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*setvariablemonitoring.RequestFields)
		field string
		want  error
	}{
		{
			name: "setMonitoringData empty",
			edit: func(fields *setvariablemonitoring.RequestFields) {
				fields.SetMonitoringData = nil
			},
			field: "setMonitoringData",
			want:  types.ErrEmptyValue,
		},
		{
			name: "setMonitoringData zero value",
			edit: func(fields *setvariablemonitoring.RequestFields) {
				clear(fields.SetMonitoringData)
			},
			field: "setMonitoringData[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := setvariablemonitoring.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				setvariablemonitoring.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() setvariablemonitoring.ResponseFields {
	return setvariablemonitoring.ResponseFields{
		SetMonitoringResult: []types.SetMonitoringResultType{
			testutil.SetMonitoringResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() setvariablemonitoring.ResponseFields {
	return setvariablemonitoring.ResponseFields{
		SetMonitoringResult: []types.SetMonitoringResultType{
			testutil.SetMonitoringResultType(),
		},
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message setvariablemonitoring.Response,
	want setvariablemonitoring.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"SetMonitoringResult",
		message.SetMonitoringResult(),
		want.SetMonitoringResult,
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
	message, err := setvariablemonitoring.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := setvariablemonitoring.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := setvariablemonitoring.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.SetMonitoringResult)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.SetMonitoringResult())
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*setvariablemonitoring.ResponseFields)
		field string
		want  error
	}{
		{
			name: "setMonitoringResult empty",
			edit: func(fields *setvariablemonitoring.ResponseFields) {
				fields.SetMonitoringResult = nil
			},
			field: "setMonitoringResult",
			want:  types.ErrEmptyValue,
		},
		{
			name: "setMonitoringResult zero value",
			edit: func(fields *setvariablemonitoring.ResponseFields) {
				clear(fields.SetMonitoringResult)
			},
			field: "setMonitoringResult[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := setvariablemonitoring.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				setvariablemonitoring.Response{},
			)
		})
	}
}
