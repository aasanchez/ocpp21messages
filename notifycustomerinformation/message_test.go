//go:build !functional && !integration

package notifycustomerinformation_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/notifycustomerinformation"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// seqNoBelowRange is a value of seqNo below range (integer, 0 <= val).
	seqNoBelowRange = -1
	// requestIdBelowRange is a value of requestId below range (integer, 0 <=
	// val).
	requestIdBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() notifycustomerinformation.RequestFields {
	return notifycustomerinformation.RequestFields{
		Data:        testutil.String512(),
		Tbc:         new(true),
		SeqNo:       testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		RequestId:   testutil.Integer(validInteger),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifycustomerinformation.RequestFields {
	return notifycustomerinformation.RequestFields{
		Data:        testutil.String512(),
		Tbc:         nil,
		SeqNo:       testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		RequestId:   testutil.Integer(validInteger),
		CustomData:  nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifycustomerinformation.Request,
	want notifycustomerinformation.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Data", message.Data(), want.Data)
	testutil.RequireEqual(t, "Tbc", message.Tbc(), want.Tbc)
	testutil.RequireEqual(t, "SeqNo", message.SeqNo(), want.SeqNo)
	testutil.RequireEqual(
		t,
		"GeneratedAt",
		message.GeneratedAt(),
		want.GeneratedAt,
	)
	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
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
	message, err := notifycustomerinformation.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifycustomerinformation.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifycustomerinformation.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Tbc = false
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Tbc() = false
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifycustomerinformation.RequestFields)
		field string
		want  error
	}{
		{
			name: "seqNo below range",
			edit: func(fields *notifycustomerinformation.RequestFields) {
				fields.SeqNo = testutil.Integer(seqNoBelowRange)
			},
			field: "seqNo",
			want:  types.ErrInvalidValue,
		},
		{
			name: "requestId below range",
			edit: func(fields *notifycustomerinformation.RequestFields) {
				fields.RequestId = testutil.Integer(requestIdBelowRange)
			},
			field: "requestId",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifycustomerinformation.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifycustomerinformation.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() notifycustomerinformation.ResponseFields {
	return notifycustomerinformation.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() notifycustomerinformation.ResponseFields {
	return notifycustomerinformation.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message notifycustomerinformation.Response,
	want notifycustomerinformation.ResponseFields,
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
	message := notifycustomerinformation.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := notifycustomerinformation.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := notifycustomerinformation.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
