//go:build !functional && !integration

package signcertificate_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/internal/testutil"
	"github.com/evcorehq/ocpp21messages/signcertificate"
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
func requestAllFields() signcertificate.RequestFields {
	return signcertificate.RequestFields{
		Csr:                 testutil.String5500(),
		CertificateType:     new(typeValue),
		RequestId:           new(testutil.Integer(validInteger)),
		HashRootCertificate: new(testutil.CertificateHashDataType()),
		CustomData:          new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() signcertificate.RequestFields {
	return signcertificate.RequestFields{
		Csr:                 testutil.String5500(),
		CertificateType:     nil,
		RequestId:           nil,
		HashRootCertificate: nil,
		CustomData:          nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message signcertificate.Request,
	want signcertificate.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Csr", message.Csr(), want.Csr)
	testutil.RequireEqual(
		t,
		"CertificateType",
		message.CertificateType(),
		want.CertificateType,
	)
	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(
		t,
		"HashRootCertificate",
		message.HashRootCertificate(),
		want.HashRootCertificate,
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
	message, err := signcertificate.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := signcertificate.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := signcertificate.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.CertificateType = types.CertificateSigningUseEnumType("")
	*fields.RequestId = types.Integer{}
	*fields.HashRootCertificate = types.CertificateHashDataType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CertificateType() = types.CertificateSigningUseEnumType("")
	*message.RequestId() = types.Integer{}
	*message.HashRootCertificate() = types.CertificateHashDataType{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*signcertificate.RequestFields)
		field string
		want  error
	}{
		{
			name: "certificateType empty",
			edit: func(fields *signcertificate.RequestFields) {
				fields.CertificateType = new(
					types.CertificateSigningUseEnumType(""),
				)
			},
			field: "certificateType",
			want:  types.ErrEmptyValue,
		},
		{
			name: "certificateType not a value",
			edit: func(fields *signcertificate.RequestFields) {
				fields.CertificateType = new(
					types.CertificateSigningUseEnumType(bogus),
				)
			},
			field: "certificateType",
			want:  types.ErrInvalidValue,
		},
		{
			name: "hashRootCertificate zero value",
			edit: func(fields *signcertificate.RequestFields) {
				fields.HashRootCertificate = new(
					types.CertificateHashDataType{},
				)
			},
			field: "hashRootCertificate",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := signcertificate.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				signcertificate.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() signcertificate.ResponseFields {
	return signcertificate.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() signcertificate.ResponseFields {
	return signcertificate.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message signcertificate.Response,
	want signcertificate.ResponseFields,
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
	message, err := signcertificate.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := signcertificate.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := signcertificate.NewResponse(fields)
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
		edit  func(*signcertificate.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *signcertificate.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *signcertificate.ResponseFields) {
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

			message, err := signcertificate.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				signcertificate.Response{},
			)
		})
	}
}
