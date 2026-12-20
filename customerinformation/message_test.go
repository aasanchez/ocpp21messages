//go:build !functional && !integration

package customerinformation_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/customerinformation"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// validInteger is the value of each integer field in the tests.
	validInteger = 1
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// requestIdBelowRange is a value of requestId below range (integer, 0 <=
	// val).
	requestIdBelowRange = -1
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() customerinformation.RequestFields {
	return customerinformation.RequestFields{
		RequestId:           testutil.Integer(validInteger),
		Report:              true,
		Clear:               true,
		CustomerIdentifier:  new(testutil.String64()),
		IdToken:             new(testutil.IdTokenType()),
		CustomerCertificate: new(testutil.CertificateHashDataType()),
		CustomData:          new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() customerinformation.RequestFields {
	return customerinformation.RequestFields{
		RequestId:           testutil.Integer(validInteger),
		Report:              true,
		Clear:               true,
		CustomerIdentifier:  nil,
		IdToken:             nil,
		CustomerCertificate: nil,
		CustomData:          nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message customerinformation.Request,
	want customerinformation.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "RequestId", message.RequestId(), want.RequestId)
	testutil.RequireEqual(t, "Report", message.Report(), want.Report)
	testutil.RequireEqual(t, "Clear", message.Clear(), want.Clear)
	testutil.RequireEqual(
		t,
		"CustomerIdentifier",
		message.CustomerIdentifier(),
		want.CustomerIdentifier,
	)
	testutil.RequireEqual(t, "IdToken", message.IdToken(), want.IdToken)
	testutil.RequireEqual(
		t,
		"CustomerCertificate",
		message.CustomerCertificate(),
		want.CustomerCertificate,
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
	message, err := customerinformation.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := customerinformation.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := customerinformation.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.CustomerIdentifier = types.String64{}
	*fields.IdToken = types.IdTokenType{}
	*fields.CustomerCertificate = types.CertificateHashDataType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CustomerIdentifier() = types.String64{}
	*message.IdToken() = types.IdTokenType{}
	*message.CustomerCertificate() = types.CertificateHashDataType{}
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*customerinformation.RequestFields)
		field string
		want  error
	}{
		{
			name: "requestId below range",
			edit: func(fields *customerinformation.RequestFields) {
				fields.RequestId = testutil.Integer(requestIdBelowRange)
			},
			field: "requestId",
			want:  types.ErrInvalidValue,
		},
		{
			name: "customerCertificate zero value",
			edit: func(fields *customerinformation.RequestFields) {
				fields.CustomerCertificate = new(
					types.CertificateHashDataType{},
				)
			},
			field: "customerCertificate",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := customerinformation.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				customerinformation.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() customerinformation.ResponseFields {
	return customerinformation.ResponseFields{
		Status:     types.CustomerInformationStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() customerinformation.ResponseFields {
	return customerinformation.ResponseFields{
		Status:     types.CustomerInformationStatusEnumTypeAccepted,
		StatusInfo: nil,
		CustomData: nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message customerinformation.Response,
	want customerinformation.ResponseFields,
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
	message, err := customerinformation.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := customerinformation.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := customerinformation.NewResponse(fields)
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
		edit  func(*customerinformation.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *customerinformation.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *customerinformation.ResponseFields) {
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

			message, err := customerinformation.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				customerinformation.Response{},
			)
		})
	}
}
