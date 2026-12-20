//go:build !functional && !integration

package certificatesigned_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/certificatesigned"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// typeValue is a value of certificateType in the tests.
	typeValue = types.CertificateSigningUseEnumTypeChargingStationCertificate
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() certificatesigned.RequestFields {
	return certificatesigned.RequestFields{
		CertificateChain: testutil.String10000(),
		CertificateType:  new(typeValue),
		RequestId:        new(testutil.Integer(validInteger)),
		CustomData:       new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() certificatesigned.RequestFields {
	return certificatesigned.RequestFields{
		CertificateChain: testutil.String10000(),
		CertificateType:  nil,
		RequestId:        nil,
		CustomData:       nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message certificatesigned.Request,
	want certificatesigned.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"CertificateChain",
		message.CertificateChain(),
		want.CertificateChain,
	)
	testutil.RequireEqual(
		t,
		"CertificateType",
		message.CertificateType(),
		want.CertificateType,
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
	message, err := certificatesigned.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := certificatesigned.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := certificatesigned.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.CertificateType = types.CertificateSigningUseEnumType("")
	*fields.RequestId = types.Integer{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CertificateType() = types.CertificateSigningUseEnumType("")
	*message.RequestId() = types.Integer{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*certificatesigned.RequestFields)
		field string
		want  error
	}{
		{
			name: "certificateType empty",
			edit: func(fields *certificatesigned.RequestFields) {
				fields.CertificateType = new(
					types.CertificateSigningUseEnumType(""),
				)
			},
			field: "certificateType",
			want:  types.ErrEmptyValue,
		},
		{
			name: "certificateType not a value",
			edit: func(fields *certificatesigned.RequestFields) {
				fields.CertificateType = new(
					types.CertificateSigningUseEnumType(bogus),
				)
			},
			field: "certificateType",
			want:  types.ErrInvalidValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := certificatesigned.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				certificatesigned.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() certificatesigned.ResponseFields {
	return certificatesigned.ResponseFields{
		Status:     types.CertificateSignedStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() certificatesigned.ResponseFields {
	return certificatesigned.ResponseFields{
		Status:     types.CertificateSignedStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message certificatesigned.Response,
	want certificatesigned.ResponseFields,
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
	message, err := certificatesigned.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := certificatesigned.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := certificatesigned.NewResponse(fields)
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
		edit  func(*certificatesigned.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *certificatesigned.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *certificatesigned.ResponseFields) {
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

			message, err := certificatesigned.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				certificatesigned.Response{},
			)
		})
	}
}
