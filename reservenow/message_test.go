//go:build !functional && !integration

package reservenow_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/reservenow"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// idBelowRange is a value of id below range (integer, 0 <= val).
	idBelowRange = -1
	// evseIdBelowRange is a value of evseId below range (integer, 0 <= val).
	evseIdBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() reservenow.RequestFields {
	return reservenow.RequestFields{
		Id:             testutil.Integer(validInteger),
		ExpiryDateTime: testutil.DateTime(),
		ConnectorType:  new(testutil.String20()),
		EvseId:         new(testutil.Integer(validInteger)),
		IdToken:        testutil.IdTokenType(),
		GroupIdToken:   new(testutil.IdTokenType()),
		CustomData:     new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() reservenow.RequestFields {
	return reservenow.RequestFields{
		Id:             testutil.Integer(validInteger),
		ExpiryDateTime: testutil.DateTime(),
		ConnectorType:  nil,
		EvseId:         nil,
		IdToken:        testutil.IdTokenType(),
		GroupIdToken:   nil,
		CustomData:     nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message reservenow.Request,
	want reservenow.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Id", message.Id(), want.Id)
	testutil.RequireEqual(
		t,
		"ExpiryDateTime",
		message.ExpiryDateTime(),
		want.ExpiryDateTime,
	)
	testutil.RequireEqual(
		t,
		"ConnectorType",
		message.ConnectorType(),
		want.ConnectorType,
	)
	testutil.RequireEqual(t, "EvseId", message.EvseId(), want.EvseId)
	testutil.RequireEqual(t, "IdToken", message.IdToken(), want.IdToken)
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
	message, err := reservenow.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := reservenow.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := reservenow.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.ConnectorType = types.String20{}
	*fields.EvseId = types.Integer{}
	*fields.GroupIdToken = types.IdTokenType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.ConnectorType() = types.String20{}
	*message.EvseId() = types.Integer{}
	*message.GroupIdToken() = types.IdTokenType{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*reservenow.RequestFields)
		field string
		want  error
	}{
		{
			name: "id below range",
			edit: func(fields *reservenow.RequestFields) {
				fields.Id = testutil.Integer(idBelowRange)
			},
			field: "id",
			want:  types.ErrInvalidValue,
		},
		{
			name: "evseId below range",
			edit: func(fields *reservenow.RequestFields) {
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

			message, err := reservenow.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				reservenow.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() reservenow.ResponseFields {
	return reservenow.ResponseFields{
		Status:     types.ReserveNowStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() reservenow.ResponseFields {
	return reservenow.ResponseFields{
		Status:     types.ReserveNowStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message reservenow.Response,
	want reservenow.ResponseFields,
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
	message, err := reservenow.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := reservenow.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := reservenow.NewResponse(fields)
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
		edit  func(*reservenow.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *reservenow.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *reservenow.ResponseFields) {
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

			message, err := reservenow.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				reservenow.Response{},
			)
		})
	}
}
