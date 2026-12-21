//go:build !functional && !integration

package notifyreport_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/notifyreport"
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
func requestAllFields() notifyreport.RequestFields {
	return notifyreport.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		Tbc:         new(true),
		SeqNo:       testutil.Integer(validInteger),
		ReportData:  []types.ReportDataType{testutil.ReportDataType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() notifyreport.RequestFields {
	return notifyreport.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		Tbc:         nil,
		SeqNo:       testutil.Integer(validInteger),
		ReportData:  nil,
		CustomData:  nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message notifyreport.Request,
	want notifyreport.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(
		t,
		"GeneratedAt",
		message.GeneratedAt(),
		want.GeneratedAt,
	)
	testutil.RequireEqual(t, "Tbc", message.Tbc(), want.Tbc)
	testutil.RequireEqual(t, "SeqNo", message.SeqNo(), want.SeqNo)
	testutil.RequireEqual(
		t,
		"ReportData",
		message.ReportData(),
		want.ReportData,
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
	message, err := notifyreport.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := notifyreport.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := notifyreport.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Tbc = false
	clear(fields.ReportData)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Tbc() = false
	clear(message.ReportData())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*notifyreport.RequestFields)
		field string
		want  error
	}{
		{
			name: "seqNo below range",
			edit: func(fields *notifyreport.RequestFields) {
				fields.SeqNo = testutil.Integer(seqNoBelowRange)
			},
			field: "seqNo",
			want:  types.ErrInvalidValue,
		},
		{
			name: "reportData zero value",
			edit: func(fields *notifyreport.RequestFields) {
				clear(fields.ReportData)
			},
			field: "reportData[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := notifyreport.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				notifyreport.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() notifyreport.ResponseFields {
	return notifyreport.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() notifyreport.ResponseFields {
	return notifyreport.ResponseFields{
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message notifyreport.Response,
	want notifyreport.ResponseFields,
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
	message := notifyreport.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message := notifyreport.NewResponse(fields)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message := notifyreport.NewResponse(fields)

	// Change the fields after the build.
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}
