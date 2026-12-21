//go:build !functional && !integration

package cleartariffs_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/cleartariffs"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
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
func requestAllFields() cleartariffs.RequestFields {
	return cleartariffs.RequestFields{
		TariffIds:  []types.String60{testutil.String60()},
		EvseId:     new(testutil.Integer(validInteger)),
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() cleartariffs.RequestFields {
	return cleartariffs.RequestFields{
		TariffIds:  nil,
		EvseId:     nil,
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message cleartariffs.Request,
	want cleartariffs.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "TariffIds", message.TariffIds(), want.TariffIds)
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
	message, err := cleartariffs.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := cleartariffs.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := cleartariffs.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.TariffIds)
	*fields.EvseId = types.Integer{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.TariffIds())
	*message.EvseId() = types.Integer{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*cleartariffs.RequestFields)
		field string
		want  error
	}{
		{
			name: "evseId below range",
			edit: func(fields *cleartariffs.RequestFields) {
				fields.EvseId = new(testutil.Integer(evseIdBelowRange))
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

			message, err := cleartariffs.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				cleartariffs.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() cleartariffs.ResponseFields {
	return cleartariffs.ResponseFields{
		ClearTariffsResult: []types.ClearTariffsResultType{
			testutil.ClearTariffsResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() cleartariffs.ResponseFields {
	return cleartariffs.ResponseFields{
		ClearTariffsResult: []types.ClearTariffsResultType{
			testutil.ClearTariffsResultType(),
		},
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message cleartariffs.Response,
	want cleartariffs.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"ClearTariffsResult",
		message.ClearTariffsResult(),
		want.ClearTariffsResult,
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
	message, err := cleartariffs.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := cleartariffs.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := cleartariffs.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.ClearTariffsResult)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.ClearTariffsResult())
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*cleartariffs.ResponseFields)
		field string
		want  error
	}{
		{
			name: "clearTariffsResult empty",
			edit: func(fields *cleartariffs.ResponseFields) {
				fields.ClearTariffsResult = nil
			},
			field: "clearTariffsResult",
			want:  types.ErrEmptyValue,
		},
		{
			name: "clearTariffsResult zero value",
			edit: func(fields *cleartariffs.ResponseFields) {
				clear(fields.ClearTariffsResult)
			},
			field: "clearTariffsResult[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := cleartariffs.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				cleartariffs.Response{},
			)
		})
	}
}
