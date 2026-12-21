//go:build !functional && !integration

package getcertificatestatus_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getcertificatestatus"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() getcertificatestatus.RequestFields {
	return getcertificatestatus.RequestFields{
		OcspRequestData: testutil.OCSPRequestDataType(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() getcertificatestatus.RequestFields {
	return getcertificatestatus.RequestFields{
		OcspRequestData: testutil.OCSPRequestDataType(),
		CustomData:      nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message getcertificatestatus.Request,
	want getcertificatestatus.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"OcspRequestData",
		message.OcspRequestData(),
		want.OcspRequestData,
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
	message, err := getcertificatestatus.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := getcertificatestatus.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := getcertificatestatus.NewRequest(fields)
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
		edit  func(*getcertificatestatus.RequestFields)
		field string
		want  error
	}{
		{
			name: "ocspRequestData zero value",
			edit: func(fields *getcertificatestatus.RequestFields) {
				fields.OcspRequestData = types.OCSPRequestDataType{}
			},
			field: "ocspRequestData",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := getcertificatestatus.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				getcertificatestatus.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() getcertificatestatus.ResponseFields {
	return getcertificatestatus.ResponseFields{
		Status:     types.GetCertificateStatusEnumTypeAccepted,
		OcspResult: new(testutil.String18000()),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() getcertificatestatus.ResponseFields {
	return getcertificatestatus.ResponseFields{
		Status:     types.GetCertificateStatusEnumTypeFailed,
		OcspResult: nil,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message getcertificatestatus.Response,
	want getcertificatestatus.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(
		t,
		"OcspResult",
		message.OcspResult(),
		want.OcspResult,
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
	message, err := getcertificatestatus.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := getcertificatestatus.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := getcertificatestatus.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.OcspResult = types.String18000{}
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.OcspResult() = types.String18000{}
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getcertificatestatus.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *getcertificatestatus.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *getcertificatestatus.ResponseFields) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
		{
			name: "ocspResult absent when status Accepted",
			edit: func(fields *getcertificatestatus.ResponseFields) {
				fields.OcspResult = nil
			},
			field: "ocspResult",
			want:  types.ErrEmptyValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := getcertificatestatus.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				getcertificatestatus.Response{},
			)
		})
	}
}
