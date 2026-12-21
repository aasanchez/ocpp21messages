//go:build !functional && !integration

package notifymonitoringreport_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/notifymonitoringreport"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// seqNoBelowRange is a value of seqNo below range (integer, 0 <= val).
	seqNoBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() notifymonitoringreport.RequestFields {
	return notifymonitoringreport.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		Tbc:         new(true),
		SeqNo:       testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		Monitor:     []types.MonitoringDataType{testutil.MonitoringDataType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifymonitoringreport.RequestFields {
	return notifymonitoringreport.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		Tbc:         nil,
		SeqNo:       testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		Monitor:     nil,
		CustomData:  nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifymonitoringreport.Request,
	want notifymonitoringreport.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(t, "Tbc", message.Tbc(), want.Tbc)
	testutil.RequireEqual(t, "SeqNo", message.SeqNo(), want.SeqNo)
	testutil.RequireEqual(
		t,
		"GeneratedAt",
		message.GeneratedAt(),
		want.GeneratedAt,
	)
	testutil.RequireEqual(t, "Monitor", message.Monitor(), want.Monitor)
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
	message, err := notifymonitoringreport.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifymonitoringreport.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifymonitoringreport.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Tbc = false
	clear(fields.Monitor)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Tbc() = false
	clear(message.Monitor())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifymonitoringreport.RequestFields)
		field string
		want  error
	}{
		{
			name: "seqNo below range",
			edit: func(fields *notifymonitoringreport.RequestFields) {
				fields.SeqNo = testutil.Integer(seqNoBelowRange)
			},
			field: "seqNo",
			want:  types.ErrInvalidValue,
		},
		{
			name: "monitor zero value",
			edit: func(fields *notifymonitoringreport.RequestFields) {
				clear(fields.Monitor)
			},
			field: "monitor[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifymonitoringreport.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifymonitoringreport.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() notifymonitoringreport.ResponseFields {
	return notifymonitoringreport.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() notifymonitoringreport.ResponseFields {
	return notifymonitoringreport.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message notifymonitoringreport.Response,
	want notifymonitoringreport.ResponseFields,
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
	message := notifymonitoringreport.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := notifymonitoringreport.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := notifymonitoringreport.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
