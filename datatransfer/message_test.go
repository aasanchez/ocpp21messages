//go:build !functional && !integration

package datatransfer_test

import (
	"encoding/json"
	"testing"

	"github.com/evcorehq/ocpp21messages/datatransfer"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() datatransfer.RequestFields {
	return datatransfer.RequestFields{
		MessageId:  new(testutil.String50()),
		Data:       json.RawMessage(`{"key":"value"}`),
		VendorId:   testutil.String255(),
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() datatransfer.RequestFields {
	return datatransfer.RequestFields{
		MessageId:  nil,
		Data:       nil,
		VendorId:   testutil.String255(),
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message datatransfer.Request,
	want datatransfer.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "MessageId", message.MessageId(), want.MessageId)
	testutil.RequireEqual(t, "Data", message.Data(), want.Data)
	testutil.RequireEqual(t, "VendorId", message.VendorId(), want.VendorId)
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
	message := datatransfer.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message := datatransfer.NewRequest(fields)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message := datatransfer.NewRequest(fields)

	// Change the fields after the build.
	*fields.MessageId = types.String50{}
	clear(fields.Data)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.MessageId() = types.String50{}
	clear(message.Data())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() datatransfer.ResponseFields {
	return datatransfer.ResponseFields{
		Status:     types.DataTransferStatusEnumTypeAccepted,
		Data:       json.RawMessage(`{"key":"value"}`),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() datatransfer.ResponseFields {
	return datatransfer.ResponseFields{
		Status:     types.DataTransferStatusEnumTypeAccepted,
		Data:       nil,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message datatransfer.Response,
	want datatransfer.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(t, "Data", message.Data(), want.Data)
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
	message, err := datatransfer.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := datatransfer.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := datatransfer.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.Data)
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.Data())
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*datatransfer.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *datatransfer.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *datatransfer.ResponseFields) {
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

			message, err := datatransfer.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				datatransfer.Response{},
			)
		})
	}
}
