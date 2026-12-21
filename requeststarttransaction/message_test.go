//go:build !functional && !integration

package requeststarttransaction_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/requeststarttransaction"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// evseIdBelowRange is a value of evseId below range (integer, 1 <= val).
	evseIdBelowRange = 0
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() requeststarttransaction.RequestFields {
	return requeststarttransaction.RequestFields{
		EvseId:          new(testutil.Integer(validInteger)),
		RemoteStartId:   testutil.Integer(validInteger),
		IdToken:         testutil.IdTokenType(),
		ChargingProfile: new(testutil.TxProfile()),
		GroupIdToken:    new(testutil.IdTokenType()),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() requeststarttransaction.RequestFields {
	return requeststarttransaction.RequestFields{
		EvseId:          nil,
		RemoteStartId:   testutil.Integer(validInteger),
		IdToken:         testutil.IdTokenType(),
		ChargingProfile: nil,
		GroupIdToken:    nil,
		CustomData:      nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message requeststarttransaction.Request,
	want requeststarttransaction.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "EvseId", message.EvseId(), want.EvseId)
	testutil.RequireEqual(
		t,
		"RemoteStartId",
		message.RemoteStartId(),
		want.RemoteStartId,
	)
	testutil.RequireEqual(t, "IdToken", message.IdToken(), want.IdToken)
	testutil.RequireEqual(
		t,
		"ChargingProfile",
		message.ChargingProfile(),
		want.ChargingProfile,
	)
	testutil.RequireEqual(
		t,
		"GroupIdToken",
		message.GroupIdToken(),
		want.GroupIdToken,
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
	message, err := requeststarttransaction.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := requeststarttransaction.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := requeststarttransaction.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.EvseId = types.Integer{}
	*fields.ChargingProfile = types.ChargingProfileType{}
	*fields.GroupIdToken = types.IdTokenType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.EvseId() = types.Integer{}
	*message.ChargingProfile() = types.ChargingProfileType{}
	*message.GroupIdToken() = types.IdTokenType{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*requeststarttransaction.RequestFields)
		field string
		want  error
	}{
		{
			name: "evseId below range",
			edit: func(fields *requeststarttransaction.RequestFields) {
				fields.EvseId = new(testutil.Integer(evseIdBelowRange))
			},
			field: "evseId",
			want:  types.ErrInvalidValue,
		},
		{
			name: "chargingProfile zero value",
			edit: func(fields *requeststarttransaction.RequestFields) {
				fields.ChargingProfile = new(types.ChargingProfileType{})
			},
			field: "chargingProfile",
			want:  nil,
		},
		{
			name: "chargingProfile purpose not TxProfile",
			edit: func(fields *requeststarttransaction.RequestFields) {
				fields.ChargingProfile = new(testutil.ChargingProfileType())
			},
			field: "chargingProfile.chargingProfilePurpose",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := requeststarttransaction.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				requeststarttransaction.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() requeststarttransaction.ResponseFields {
	return requeststarttransaction.ResponseFields{
		Status:        types.RequestStartStopStatusEnumTypeAccepted,
		TransactionId: new(testutil.Identifier36()),
		StatusInfo:    new(testutil.StatusInfoType()),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() requeststarttransaction.ResponseFields {
	return requeststarttransaction.ResponseFields{
		Status:        types.RequestStartStopStatusEnumTypeAccepted,
		TransactionId: nil,
		StatusInfo:    nil,
		CustomData:    nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message requeststarttransaction.Response,
	want requeststarttransaction.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(
		t,
		"TransactionId",
		message.TransactionId(),
		want.TransactionId,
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
	message, err := requeststarttransaction.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := requeststarttransaction.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := requeststarttransaction.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.TransactionId = types.IdentifierString36{}
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.TransactionId() = types.IdentifierString36{}
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*requeststarttransaction.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *requeststarttransaction.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *requeststarttransaction.ResponseFields) {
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

			message, err := requeststarttransaction.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				requeststarttransaction.Response{},
			)
		})
	}
}
