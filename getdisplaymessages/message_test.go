//go:build !functional && !integration

package getdisplaymessages_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getdisplaymessages"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// idBelowRange is a value of id below range (integer, 0 <= val).
	idBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() getdisplaymessages.RequestFields {
	return getdisplaymessages.RequestFields{
		Id:         []types.Integer{testutil.Integer(validInteger)},
		RequestId:  testutil.Integer(validInteger),
		Priority:   new(types.MessagePriorityEnumTypeAlwaysFront),
		State:      new(types.MessageStateEnumTypeCharging),
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() getdisplaymessages.RequestFields {
	return getdisplaymessages.RequestFields{
		Id:         nil,
		RequestId:  testutil.Integer(validInteger),
		Priority:   nil,
		State:      nil,
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message getdisplaymessages.Request,
	want getdisplaymessages.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Id", message.Id(), want.Id)
	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(t, "Priority", message.Priority(), want.Priority)
	testutil.RequireEqual(t, "State", message.State(), want.State)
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
	message, err := getdisplaymessages.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := getdisplaymessages.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := getdisplaymessages.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.Id)
	*fields.Priority = types.MessagePriorityEnumType("")
	*fields.State = types.MessageStateEnumType("")
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.Id())
	*message.Priority() = types.MessagePriorityEnumType("")
	*message.State() = types.MessageStateEnumType("")
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

//nolint:funlen // A table of test cases.
func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getdisplaymessages.RequestFields)
		field string
		want  error
	}{
		{
			name: "id below range",
			edit: func(fields *getdisplaymessages.RequestFields) {
				fields.Id = []types.Integer{testutil.Integer(idBelowRange)}
			},
			field: "id[0]",
			want:  types.ErrInvalidValue,
		},
		{
			name: "priority empty",
			edit: func(fields *getdisplaymessages.RequestFields) {
				fields.Priority = new(types.MessagePriorityEnumType(""))
			},
			field: "priority",
			want:  types.ErrEmptyValue,
		},
		{
			name: "priority not a value",
			edit: func(fields *getdisplaymessages.RequestFields) {
				fields.Priority = new(types.MessagePriorityEnumType(bogus))
			},
			field: "priority",
			want:  types.ErrInvalidValue,
		},
		{
			name: "state empty",
			edit: func(fields *getdisplaymessages.RequestFields) {
				fields.State = new(types.MessageStateEnumType(""))
			},
			field: "state",
			want:  types.ErrEmptyValue,
		},
		{
			name: "state not a value",
			edit: func(fields *getdisplaymessages.RequestFields) {
				fields.State = new(types.MessageStateEnumType(bogus))
			},
			field: "state",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := getdisplaymessages.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				getdisplaymessages.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() getdisplaymessages.ResponseFields {
	return getdisplaymessages.ResponseFields{
		Status:     types.GetDisplayMessagesStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() getdisplaymessages.ResponseFields {
	return getdisplaymessages.ResponseFields{
		Status:     types.GetDisplayMessagesStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message getdisplaymessages.Response,
	want getdisplaymessages.ResponseFields,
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
	message, err := getdisplaymessages.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := getdisplaymessages.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := getdisplaymessages.NewResponse(fields)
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
		edit  func(*getdisplaymessages.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *getdisplaymessages.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *getdisplaymessages.ResponseFields) {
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

			message, err := getdisplaymessages.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				getdisplaymessages.Response{},
			)
		})
	}
}
