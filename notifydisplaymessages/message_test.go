//go:build !functional && !integration

package notifydisplaymessages_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/notifydisplaymessages"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() notifydisplaymessages.RequestFields {
	return notifydisplaymessages.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		Tbc:         new(true),
		MessageInfo: []types.MessageInfoType{testutil.MessageInfoType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifydisplaymessages.RequestFields {
	return notifydisplaymessages.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		Tbc:         nil,
		MessageInfo: nil,
		CustomData:  nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifydisplaymessages.Request,
	want notifydisplaymessages.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(t, "Tbc", message.Tbc(), want.Tbc)
	testutil.RequireEqual(
		t,
		"MessageInfo",
		message.MessageInfo(),
		want.MessageInfo,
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
	message, err := notifydisplaymessages.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifydisplaymessages.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifydisplaymessages.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Tbc = false
	clear(fields.MessageInfo)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Tbc() = false
	clear(message.MessageInfo())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifydisplaymessages.RequestFields)
		field string
		want  error
	}{
		{
			name: "messageInfo zero value",
			edit: func(fields *notifydisplaymessages.RequestFields) {
				clear(fields.MessageInfo)
			},
			field: "messageInfo[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifydisplaymessages.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifydisplaymessages.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() notifydisplaymessages.ResponseFields {
	return notifydisplaymessages.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() notifydisplaymessages.ResponseFields {
	return notifydisplaymessages.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message notifydisplaymessages.Response,
	want notifydisplaymessages.ResponseFields,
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
	message := notifydisplaymessages.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := notifydisplaymessages.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := notifydisplaymessages.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
