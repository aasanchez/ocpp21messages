//go:build !functional && !integration

package vatnumbervalidation_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/vatnumbervalidation"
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
func requestAllFields() vatnumbervalidation.RequestFields {
	return vatnumbervalidation.RequestFields{
		VatNumber:  testutil.String20(),
		EvseId:     new(testutil.Integer(validInteger)),
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() vatnumbervalidation.RequestFields {
	return vatnumbervalidation.RequestFields{
		VatNumber:  testutil.String20(),
		EvseId:     nil,
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message vatnumbervalidation.Request,
	want vatnumbervalidation.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "VatNumber", message.VatNumber(), want.VatNumber)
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
	message, err := vatnumbervalidation.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := vatnumbervalidation.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := vatnumbervalidation.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.EvseId = types.Integer{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.EvseId() = types.Integer{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*vatnumbervalidation.RequestFields)
		field string
		want  error
	}{
		{
			name: "evseId below range",
			edit: func(fields *vatnumbervalidation.RequestFields) {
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

			message, err := vatnumbervalidation.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				vatnumbervalidation.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() vatnumbervalidation.ResponseFields {
	return vatnumbervalidation.ResponseFields{
		VatNumber:  testutil.String20(),
		EvseId:     new(testutil.Integer(validInteger)),
		Status:     types.GenericStatusEnumTypeAccepted,
		Company:    new(testutil.AddressType()),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() vatnumbervalidation.ResponseFields {
	return vatnumbervalidation.ResponseFields{
		VatNumber:  testutil.String20(),
		EvseId:     nil,
		Status:     types.GenericStatusEnumTypeAccepted,
		Company:    nil,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message vatnumbervalidation.Response,
	want vatnumbervalidation.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "VatNumber", message.VatNumber(), want.VatNumber)
	testutil.RequireEqual(t, "EvseId", message.EvseId(), want.EvseId)
	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(t, "Company", message.Company(), want.Company)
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
	message, err := vatnumbervalidation.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := vatnumbervalidation.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := vatnumbervalidation.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.EvseId = types.Integer{}
	*fields.Company = types.AddressType{}
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.EvseId() = types.Integer{}
	*message.Company() = types.AddressType{}
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*vatnumbervalidation.ResponseFields)
		field string
		want  error
	}{
		{
			name: "evseId below range",
			edit: func(fields *vatnumbervalidation.ResponseFields) {
				fields.EvseId = new(testutil.Integer(evseIdBelowRange))
			},
			field: "evseId",
			want:  types.ErrInvalidValue,
		},
		{
			name: "status empty",
			edit: func(fields *vatnumbervalidation.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *vatnumbervalidation.ResponseFields) {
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

			message, err := vatnumbervalidation.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				vatnumbervalidation.Response{},
			)
		})
	}
}
