//go:build !functional && !integration

package notifyperiodiceventstream_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/notifyperiodiceventstream"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// idBelowRange is a value of id below range (integer, 0 <= val).
	idBelowRange = -1
	// pendingBelowRange is a value of pending below range (integer, 0 <= val).
	pendingBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() notifyperiodiceventstream.RequestFields {
	return notifyperiodiceventstream.RequestFields{
		Id:       testutil.Integer(validInteger),
		Pending:  testutil.Integer(validInteger),
		Basetime: testutil.DateTime(),
		Data: []types.StreamDataElementType{
			testutil.StreamDataElementType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifyperiodiceventstream.RequestFields {
	return notifyperiodiceventstream.RequestFields{
		Id:       testutil.Integer(validInteger),
		Pending:  testutil.Integer(validInteger),
		Basetime: testutil.DateTime(),
		Data: []types.StreamDataElementType{
			testutil.StreamDataElementType(),
		},
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifyperiodiceventstream.Request,
	want notifyperiodiceventstream.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Id", message.Id(), want.Id)
	testutil.RequireEqual(t, "Pending", message.Pending(), want.Pending)
	testutil.RequireEqual(t, "Basetime", message.Basetime(), want.Basetime)
	testutil.RequireEqual(t, "Data", message.Data(), want.Data)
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
	message, err := notifyperiodiceventstream.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifyperiodiceventstream.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifyperiodiceventstream.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.Data)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.Data())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifyperiodiceventstream.RequestFields)
		field string
		want  error
	}{
		{
			name: "id below range",
			edit: func(fields *notifyperiodiceventstream.RequestFields) {
				fields.Id = testutil.Integer(idBelowRange)
			},
			field: "id",
			want:  types.ErrInvalidValue,
		},
		{
			name: "pending below range",
			edit: func(fields *notifyperiodiceventstream.RequestFields) {
				fields.Pending = testutil.Integer(pendingBelowRange)
			},
			field: "pending",
			want:  types.ErrInvalidValue,
		},
		{
			name: "data empty",
			edit: func(fields *notifyperiodiceventstream.RequestFields) {
				fields.Data = nil
			},
			field: "data",
			want:  types.ErrEmptyValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifyperiodiceventstream.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifyperiodiceventstream.Request{},
			)
		})
	}
}
