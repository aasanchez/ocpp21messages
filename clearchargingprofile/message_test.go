//go:build !functional && !integration

package clearchargingprofile_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/clearchargingprofile"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() clearchargingprofile.RequestFields {
	return clearchargingprofile.RequestFields{
		ChargingProfileId:       new(testutil.Integer(validInteger)),
		ChargingProfileCriteria: new(testutil.ClearChargingProfileType()),
		CustomData:              new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() clearchargingprofile.RequestFields {
	return clearchargingprofile.RequestFields{
		ChargingProfileId:       nil,
		ChargingProfileCriteria: nil,
		CustomData:              nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message clearchargingprofile.Request,
	want clearchargingprofile.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"ChargingProfileId",
		message.ChargingProfileId(),
		want.ChargingProfileId,
	)
	testutil.RequireEqual(
		t,
		"ChargingProfileCriteria",
		message.ChargingProfileCriteria(),
		want.ChargingProfileCriteria,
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
	message := clearchargingprofile.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message := clearchargingprofile.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message := clearchargingprofile.NewRequest(fields)

	// Change the fields after the build.
	*fields.ChargingProfileId = types.Integer{}
	*fields.ChargingProfileCriteria = types.ClearChargingProfileType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.ChargingProfileId() = types.Integer{}
	*message.ChargingProfileCriteria() = types.ClearChargingProfileType{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() clearchargingprofile.ResponseFields {
	return clearchargingprofile.ResponseFields{
		Status:     types.ClearChargingProfileStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() clearchargingprofile.ResponseFields {
	return clearchargingprofile.ResponseFields{
		Status:     types.ClearChargingProfileStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message clearchargingprofile.Response,
	want clearchargingprofile.ResponseFields,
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
	message, err := clearchargingprofile.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := clearchargingprofile.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := clearchargingprofile.NewResponse(fields)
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
		edit  func(*clearchargingprofile.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *clearchargingprofile.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *clearchargingprofile.ResponseFields) {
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

			message, err := clearchargingprofile.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				clearchargingprofile.Response{},
			)
		})
	}
}
