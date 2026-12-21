//go:build !functional && !integration

package getinstalledcertificateids_test

import (
	"testing"

	"github.com/evcorehq/ocpp21messages/getinstalledcertificateids"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// status is a value of status in the tests.
	status = types.GetInstalledCertificateStatusEnumTypeAccepted
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() getinstalledcertificateids.RequestFields {
	return getinstalledcertificateids.RequestFields{
		CertificateType: []types.GetCertificateIdUseEnumType{
			types.GetCertificateIdUseEnumTypeV2GRootCertificate,
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() getinstalledcertificateids.RequestFields {
	return getinstalledcertificateids.RequestFields{
		CertificateType: nil,
		CustomData:      nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message getinstalledcertificateids.Request,
	want getinstalledcertificateids.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"CertificateType",
		message.CertificateType(),
		want.CertificateType,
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
	message, err := getinstalledcertificateids.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := getinstalledcertificateids.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := getinstalledcertificateids.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.CertificateType)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.CertificateType())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getinstalledcertificateids.RequestFields)
		field string
		want  error
	}{
		{
			name: "certificateType item empty",
			edit: func(fields *getinstalledcertificateids.RequestFields) {
				clear(fields.CertificateType)
			},
			field: "certificateType[0]",
			want:  types.ErrEmptyValue,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := getinstalledcertificateids.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				getinstalledcertificateids.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() getinstalledcertificateids.ResponseFields {
	return getinstalledcertificateids.ResponseFields{
		Status: status,
		CertificateHashDataChain: []types.CertificateHashDataChainType{
			testutil.CertificateHashDataChainType(),
		},
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() getinstalledcertificateids.ResponseFields {
	return getinstalledcertificateids.ResponseFields{
		Status:                   status,
		CertificateHashDataChain: nil,
		StatusInfo:               nil,
		CustomData:               nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message getinstalledcertificateids.Response,
	want getinstalledcertificateids.ResponseFields,
) {
	t.Helper()

	testutil.RequireEqual(t, "Status", message.Status(), want.Status)
	testutil.RequireEqual(
		t,
		"CertificateHashDataChain",
		message.CertificateHashDataChain(),
		want.CertificateHashDataChain,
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
	message, err := getinstalledcertificateids.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := getinstalledcertificateids.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := getinstalledcertificateids.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	clear(fields.CertificateHashDataChain)
	*fields.StatusInfo = types.StatusInfoType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	clear(message.CertificateHashDataChain())
	*message.StatusInfo() = types.StatusInfoType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*getinstalledcertificateids.ResponseFields)
		field string
		want  error
	}{
		{
			name: "status empty",
			edit: func(fields *getinstalledcertificateids.ResponseFields) {
				fields.Status = ""
			},
			field: "status",
			want:  types.ErrEmptyValue,
		},
		{
			name: "status not a value",
			edit: func(fields *getinstalledcertificateids.ResponseFields) {
				fields.Status = bogus
			},
			field: "status",
			want:  types.ErrInvalidValue,
		},
		{
			name: "certificateHashDataChain zero value",
			edit: func(fields *getinstalledcertificateids.ResponseFields) {
				clear(fields.CertificateHashDataChain)
			},
			field: "certificateHashDataChain[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := getinstalledcertificateids.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				getinstalledcertificateids.Response{},
			)
		})
	}
}
