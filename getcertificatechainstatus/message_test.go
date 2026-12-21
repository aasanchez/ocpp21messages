//go:build !functional && !integration

package getcertificatechainstatus_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21messages/getcertificatechainstatus"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// certificateStatusRequestsTooMany is one item more than the maximum of
	// certificateStatusRequests (1..4).
	certificateStatusRequestsTooMany = 5
	// certificateStatusTooMany is one item more than the maximum of
	// certificateStatus (1..4).
	certificateStatusTooMany = 5
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() getcertificatechainstatus.RequestFields {
	return getcertificatechainstatus.RequestFields{
		CertificateStatusRequests: []types.CertificateStatusRequestInfoType{
			testutil.CertificateStatusRequestInfoType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() getcertificatechainstatus.RequestFields {
	return getcertificatechainstatus.RequestFields{
		CertificateStatusRequests: []types.CertificateStatusRequestInfoType{
			testutil.CertificateStatusRequestInfoType(),
		},
		CustomData: nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message getcertificatechainstatus.Request,
	want getcertificatechainstatus.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"CertificateStatusRequests",
		message.CertificateStatusRequests(),
		want.CertificateStatusRequests,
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
	message, err := getcertificatechainstatus.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := getcertificatechainstatus.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := getcertificatechainstatus.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.CertificateStatusRequests)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.CertificateStatusRequests())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getcertificatechainstatus.RequestFields)
		field string
		want  error
	}{
		{
			name: "certificateStatusRequests empty",
			edit: func(fields *getcertificatechainstatus.RequestFields) {
				fields.CertificateStatusRequests = nil
			},
			field: "certificateStatusRequests",
			want:  types.ErrEmptyValue,
		},
		{
			name: "certificateStatusRequests too many items",
			edit: func(fields *getcertificatechainstatus.RequestFields) {
				fields.CertificateStatusRequests = slices.Repeat(
					fields.CertificateStatusRequests,
					certificateStatusRequestsTooMany,
				)
			},
			field: "certificateStatusRequests",
			want:  types.ErrInvalidValue,
		},
		{
			name: "certificateStatusRequests zero value",
			edit: func(fields *getcertificatechainstatus.RequestFields) {
				clear(fields.CertificateStatusRequests)
			},
			field: "certificateStatusRequests[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := getcertificatechainstatus.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				getcertificatechainstatus.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() getcertificatechainstatus.ResponseFields {
	return getcertificatechainstatus.ResponseFields{
		CertificateStatus: []types.CertificateStatusType{
			testutil.CertificateStatusType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() getcertificatechainstatus.ResponseFields {
	return getcertificatechainstatus.ResponseFields{
		CertificateStatus: []types.CertificateStatusType{
			testutil.CertificateStatusType(),
		},
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message getcertificatechainstatus.Response,
	want getcertificatechainstatus.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"CertificateStatus",
		message.CertificateStatus(),
		want.CertificateStatus,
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
	message, err := getcertificatechainstatus.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := getcertificatechainstatus.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := getcertificatechainstatus.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.CertificateStatus)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.CertificateStatus())
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getcertificatechainstatus.ResponseFields)
		field string
		want  error
	}{
		{
			name: "certificateStatus empty",
			edit: func(fields *getcertificatechainstatus.ResponseFields) {
				fields.CertificateStatus = nil
			},
			field: "certificateStatus",
			want:  types.ErrEmptyValue,
		},
		{
			name: "certificateStatus too many items",
			edit: func(fields *getcertificatechainstatus.ResponseFields) {
				fields.CertificateStatus = slices.Repeat(
					fields.CertificateStatus,
					certificateStatusTooMany,
				)
			},
			field: "certificateStatus",
			want:  types.ErrInvalidValue,
		},
		{
			name: "certificateStatus zero value",
			edit: func(fields *getcertificatechainstatus.ResponseFields) {
				clear(fields.CertificateStatus)
			},
			field: "certificateStatus[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := getcertificatechainstatus.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				getcertificatechainstatus.Response{},
			)
		})
	}
}
