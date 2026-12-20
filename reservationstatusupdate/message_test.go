//go:build !functional && !integration

package reservationstatusupdate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/reservationstatusupdate"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// reservationIdBelowRange is a value of reservationId below range (integer,
	// 0 <= val).
	reservationIdBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() reservationstatusupdate.RequestFields {
	return reservationstatusupdate.RequestFields{
		ReservationId:           testutil.Integer(validInteger),
		ReservationUpdateStatus: types.ReservationUpdateStatusEnumTypeExpired,
		CustomData:              new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() reservationstatusupdate.RequestFields {
	return reservationstatusupdate.RequestFields{
		ReservationId:           testutil.Integer(validInteger),
		ReservationUpdateStatus: types.ReservationUpdateStatusEnumTypeExpired,
		CustomData:              nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message reservationstatusupdate.Request,
	want reservationstatusupdate.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"ReservationId",
		message.ReservationId(),
		want.ReservationId,
	)
	testutil.RequireEqual(
		t,
		"ReservationUpdateStatus",
		message.ReservationUpdateStatus(),
		want.ReservationUpdateStatus,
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
	message, err := reservationstatusupdate.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := reservationstatusupdate.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := reservationstatusupdate.NewRequest(fields)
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
		edit  func(*reservationstatusupdate.RequestFields)
		field string
		want  error
	}{
		{
			name: "reservationId below range",
			edit: func(fields *reservationstatusupdate.RequestFields) {
				fields.ReservationId = testutil.Integer(reservationIdBelowRange)
			},
			field: "reservationId",
			want:  types.ErrInvalidValue,
		},
		{
			name: "reservationUpdateStatus empty",
			edit: func(fields *reservationstatusupdate.RequestFields) {
				fields.ReservationUpdateStatus = ""
			},
			field: "reservationUpdateStatus",
			want:  types.ErrEmptyValue,
		},
		{
			name: "reservationUpdateStatus not a value",
			edit: func(fields *reservationstatusupdate.RequestFields) {
				fields.ReservationUpdateStatus = bogus
			},
			field: "reservationUpdateStatus",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := reservationstatusupdate.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				reservationstatusupdate.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() reservationstatusupdate.ResponseFields {
	return reservationstatusupdate.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() reservationstatusupdate.ResponseFields {
	return reservationstatusupdate.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message reservationstatusupdate.Response,
	want reservationstatusupdate.ResponseFields,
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
	message := reservationstatusupdate.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := reservationstatusupdate.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := reservationstatusupdate.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
