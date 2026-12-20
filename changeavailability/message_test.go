//go:build !functional && !integration

package changeavailability_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/changeavailability"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() changeavailability.RequestFields {
	return changeavailability.RequestFields{
		OperationalStatus: types.OperationalStatusEnumTypeInoperative,
		Evse:              new(testutil.EVSEType()),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() changeavailability.RequestFields {
	return changeavailability.RequestFields{
		OperationalStatus: types.OperationalStatusEnumTypeInoperative,
		Evse:              nil,
		CustomData:        nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message changeavailability.Request,
	want changeavailability.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"OperationalStatus",
		message.OperationalStatus(),
		want.OperationalStatus,
	)
	testutil.RequireEqual(t, "Evse", message.Evse(), want.Evse)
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
	message, err := changeavailability.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := changeavailability.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := changeavailability.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Evse = types.EVSEType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Evse() = types.EVSEType{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*changeavailability.RequestFields)
		field string
		want  error
	}{
		{
			name: "operationalStatus empty",
			edit: func(fields *changeavailability.RequestFields) {
				fields.OperationalStatus = ""
			},
			field: "operationalStatus",
			want:  types.ErrEmptyValue,
		},
		{
			name: "operationalStatus not a value",
			edit: func(fields *changeavailability.RequestFields) {
				fields.OperationalStatus = bogus
			},
			field: "operationalStatus",
			want:  types.ErrInvalidValue,
		},
		{
			name: "evse zero value",
			edit: func(fields *changeavailability.RequestFields) {
				fields.Evse = new(types.EVSEType{})
			},
			field: "evse",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := changeavailability.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				changeavailability.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() changeavailability.ResponseFields {
	return changeavailability.ResponseFields{
		Status:     types.ChangeAvailabilityStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() changeavailability.ResponseFields {
	return changeavailability.ResponseFields{
		Status:     types.ChangeAvailabilityStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message changeavailability.Response,
	want changeavailability.ResponseFields,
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
	message, err := changeavailability.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := changeavailability.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := changeavailability.NewResponse(fields)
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
		edit  func(*changeavailability.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *changeavailability.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *changeavailability.ResponseFields) {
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

			message, err := changeavailability.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				changeavailability.Response{},
			)
		})
	}
}
