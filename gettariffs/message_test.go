//go:build !functional && !integration

package gettariffs_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/gettariffs"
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
func requestAllFields() gettariffs.RequestFields {
	return gettariffs.RequestFields{
		EvseId:     testutil.Integer(validInteger),
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() gettariffs.RequestFields {
	return gettariffs.RequestFields{
		EvseId:     testutil.Integer(validInteger),
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message gettariffs.Request,
	want gettariffs.RequestFields,
) {
	t.Helper()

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
	message, err := gettariffs.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := gettariffs.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := gettariffs.NewRequest(fields)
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
		edit  func(*gettariffs.RequestFields)
		field string
		want  error
	}{
		{
			name: "evseId below range",
			edit: func(fields *gettariffs.RequestFields) {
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

			message, err := gettariffs.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				gettariffs.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() gettariffs.ResponseFields {
	return gettariffs.ResponseFields{
		Status: types.TariffGetStatusEnumTypeAccepted,
		TariffAssignments: []types.TariffAssignmentType{
			testutil.TariffAssignmentType(),
		},
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() gettariffs.ResponseFields {
	return gettariffs.ResponseFields{
		Status:            types.TariffGetStatusEnumTypeAccepted,
		TariffAssignments: nil,
		StatusInfo:        nil,
		CustomData:        nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message gettariffs.Response,
	want gettariffs.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(
		t,
		"TariffAssignments",
		message.TariffAssignments(),
		want.TariffAssignments,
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
	message, err := gettariffs.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := gettariffs.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := gettariffs.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.TariffAssignments)
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.TariffAssignments())
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*gettariffs.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *gettariffs.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *gettariffs.ResponseFields) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
		{
			name: "tariffAssignments zero value",
			edit: func(fields *gettariffs.ResponseFields) {
				clear(fields.TariffAssignments)
			},
			field: "tariffAssignments[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := gettariffs.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				gettariffs.Response{},
			)
		})
	}
}
