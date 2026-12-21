//go:build !functional && !integration

package reportchargingprofiles_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/reportchargingprofiles"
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
func requestAllFields() reportchargingprofiles.RequestFields {
	return reportchargingprofiles.RequestFields{
		RequestId:           testutil.Integer(validInteger),
		ChargingLimitSource: testutil.String20(),
		Tbc:                 new(true),
		EvseId:              testutil.Integer(validInteger),
		ChargingProfile: []types.ChargingProfileType{
			testutil.ChargingProfileType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() reportchargingprofiles.RequestFields {
	return reportchargingprofiles.RequestFields{
		RequestId:           testutil.Integer(validInteger),
		ChargingLimitSource: testutil.String20(),
		Tbc:                 nil,
		EvseId:              testutil.Integer(validInteger),
		ChargingProfile: []types.ChargingProfileType{
			testutil.ChargingProfileType(),
		},
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message reportchargingprofiles.Request,
	want reportchargingprofiles.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(
		t,
		"ChargingLimitSource",
		message.ChargingLimitSource(),
		want.ChargingLimitSource,
	)
	testutil.RequireEqual(t, "Tbc", message.Tbc(), want.Tbc)
	testutil.RequireEqual(t, "EvseId", message.EvseId(), want.EvseId)
	testutil.RequireEqual(
		t,
		"ChargingProfile",
		message.ChargingProfile(),
		want.ChargingProfile,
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
	message, err := reportchargingprofiles.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := reportchargingprofiles.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := reportchargingprofiles.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Tbc = false
	clear(fields.ChargingProfile)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Tbc() = false
	clear(message.ChargingProfile())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*reportchargingprofiles.RequestFields)
		field string
		want  error
	}{
		{
			name: "evseId below range",
			edit: func(fields *reportchargingprofiles.RequestFields) {
				fields.EvseId = testutil.Integer(evseIdBelowRange)
			},
			field: "evseId",
			want:  types.ErrInvalidValue,
		},
		{
			name: "chargingProfile empty",
			edit: func(fields *reportchargingprofiles.RequestFields) {
				fields.ChargingProfile = nil
			},
			field: "chargingProfile",
			want:  types.ErrEmptyValue,
		},
		{
			name: "chargingProfile zero value",
			edit: func(fields *reportchargingprofiles.RequestFields) {
				clear(fields.ChargingProfile)
			},
			field: "chargingProfile[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := reportchargingprofiles.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				reportchargingprofiles.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() reportchargingprofiles.ResponseFields {
	return reportchargingprofiles.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() reportchargingprofiles.ResponseFields {
	return reportchargingprofiles.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message reportchargingprofiles.Response,
	want reportchargingprofiles.ResponseFields,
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
	message := reportchargingprofiles.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := reportchargingprofiles.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := reportchargingprofiles.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
