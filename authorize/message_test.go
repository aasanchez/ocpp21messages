//go:build !functional && !integration

package authorize_test

import (
	"slices"
	"testing"

	"github.com/evcorehq/ocpp21messages/authorize"
	"github.com/evcorehq/ocpp21messages/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
)

const (
	// bogus is not a value of any enumeration.
	bogus = "Bogus"
	// iso15118CertificateHashDataTooMany is one item more than the maximum of
	// iso15118CertificateHashData (0..4).
	iso15118CertificateHashDataTooMany = 5
	// certificateStatus is a value of certificateStatus in the tests.
	certificateStatus = types.AuthorizeCertificateStatusEnumTypeAccepted
)

// requestAllFields returns RequestFields with every field set: optional fields
// too, and one item in each list.
func requestAllFields() authorize.RequestFields {
	return authorize.RequestFields{
		Certificate: new(testutil.String10000()),
		IdToken:     testutil.IdTokenType(),
		Iso15118CertificateHashData: []types.OCSPRequestDataType{
			testutil.OCSPRequestDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// requestRequiredFields returns RequestFields with only the required fields
// set.
func requestRequiredFields() authorize.RequestFields {
	return authorize.RequestFields{
		Certificate:                 nil,
		IdToken:                     testutil.IdTokenType(),
		Iso15118CertificateHashData: nil,
		CustomData:                  nil,
	}
}

// requireRequest checks that each accessor of message returns the field of
// want.
func requireRequest(
	t *testing.T,
	message authorize.Request,
	want authorize.RequestFields,
) {
	t.Helper()

	testutil.RequireEqual(
		t,
		"Certificate",
		message.Certificate(),
		want.Certificate,
	)
	testutil.RequireEqual(t, "IdToken", message.IdToken(), want.IdToken)
	testutil.RequireEqual(
		t,
		"Iso15118CertificateHashData",
		message.Iso15118CertificateHashData(),
		want.Iso15118CertificateHashData,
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
	message, err := authorize.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := requestRequiredFields()
	message, err := authorize.NewRequest(fields)
	testutil.RequireNoError(t, err)

	requireRequest(t, message, fields)
}

func TestNewRequest_Copies(t *testing.T) {
	t.Parallel()

	fields := requestAllFields()
	message, err := authorize.NewRequest(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.Certificate = types.String10000{}
	clear(fields.Iso15118CertificateHashData)
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.Certificate() = types.String10000{}
	clear(message.Iso15118CertificateHashData())
	*message.CustomData() = types.CustomDataType{}

	requireRequest(t, message, requestAllFields())
}

func TestNewRequest_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*authorize.RequestFields)
		field string
		want  error
	}{
		{
			name: "iso15118CertificateHashData too many items",
			edit: func(fields *authorize.RequestFields) {
				fields.Iso15118CertificateHashData = slices.Repeat(
					fields.Iso15118CertificateHashData,
					iso15118CertificateHashDataTooMany,
				)
			},
			field: "iso15118CertificateHashData",
			want:  types.ErrInvalidValue,
		},
		{
			name: "iso15118CertificateHashData zero value",
			edit: func(fields *authorize.RequestFields) {
				clear(fields.Iso15118CertificateHashData)
			},
			field: "iso15118CertificateHashData[0]",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := requestAllFields()
			test.edit(&fields)

			message, err := authorize.NewRequest(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewRequest()",
				message,
				authorize.Request{},
			)
		})
	}
}

// responseAllFields returns ResponseFields with every field set: optional
// fields too, and one item in each list.
func responseAllFields() authorize.ResponseFields {
	return authorize.ResponseFields{
		CertificateStatus: new(certificateStatus),
		AllowedEnergyTransfer: []types.EnergyTransferModeEnumType{
			types.EnergyTransferModeEnumTypeACsinglephase,
		},
		IdTokenInfo: testutil.IdTokenInfoType(),
		Tariff:      new(testutil.TariffType()),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// responseRequiredFields returns ResponseFields with only the required fields
// set.
func responseRequiredFields() authorize.ResponseFields {
	return authorize.ResponseFields{
		CertificateStatus:     nil,
		AllowedEnergyTransfer: nil,
		IdTokenInfo:           testutil.IdTokenInfoType(),
		Tariff:                nil,
		CustomData:            nil,
	}
}

// requireResponse checks that each accessor of message returns the field of
// want.
func requireResponse(
	t *testing.T,
	message authorize.Response,
	want authorize.ResponseFields,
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
		"AllowedEnergyTransfer",
		message.AllowedEnergyTransfer(),
		want.AllowedEnergyTransfer,
	)
	testutil.RequireEqual(
		t,
		"IdTokenInfo",
		message.IdTokenInfo(),
		want.IdTokenInfo,
	)
	testutil.RequireEqual(t, "Tariff", message.Tariff(), want.Tariff)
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
	message, err := authorize.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_RequiredFields(t *testing.T) {
	t.Parallel()

	fields := responseRequiredFields()
	message, err := authorize.NewResponse(fields)
	testutil.RequireNoError(t, err)

	requireResponse(t, message, fields)
}

func TestNewResponse_Copies(t *testing.T) {
	t.Parallel()

	fields := responseAllFields()
	message, err := authorize.NewResponse(fields)
	testutil.RequireNoError(t, err)

	// Change the fields after the build.
	*fields.CertificateStatus = types.AuthorizeCertificateStatusEnumType("")
	clear(fields.AllowedEnergyTransfer)
	*fields.Tariff = types.TariffType{}
	*fields.CustomData = types.CustomDataType{}

	// Change the values that the accessors return.
	*message.CertificateStatus() = types.AuthorizeCertificateStatusEnumType("")
	clear(message.AllowedEnergyTransfer())
	*message.Tariff() = types.TariffType{}
	*message.CustomData() = types.CustomDataType{}

	requireResponse(t, message, responseAllFields())
}

//nolint:funlen // A table of test cases.
func TestNewResponse_Errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		edit  func(*authorize.ResponseFields)
		field string
		want  error
	}{
		{
			name: "certificateStatus empty",
			edit: func(fields *authorize.ResponseFields) {
				fields.CertificateStatus = new(
					types.AuthorizeCertificateStatusEnumType(""),
				)
			},
			field: "certificateStatus",
			want:  types.ErrEmptyValue,
		},
		{
			name: "certificateStatus not a value",
			edit: func(fields *authorize.ResponseFields) {
				fields.CertificateStatus = new(
					types.AuthorizeCertificateStatusEnumType(bogus),
				)
			},
			field: "certificateStatus",
			want:  types.ErrInvalidValue,
		},
		{
			name: "allowedEnergyTransfer item empty",
			edit: func(fields *authorize.ResponseFields) {
				clear(fields.AllowedEnergyTransfer)
			},
			field: "allowedEnergyTransfer[0]",
			want:  types.ErrEmptyValue,
		},
		{
			name: "idTokenInfo zero value",
			edit: func(fields *authorize.ResponseFields) {
				fields.IdTokenInfo = types.IdTokenInfoType{}
			},
			field: "idTokenInfo",
			want:  nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fields := responseAllFields()
			test.edit(&fields)

			message, err := authorize.NewResponse(fields)
			testutil.RequireFieldError(t, err, test.field, test.want)
			testutil.RequireEqual(
				t,
				"NewResponse()",
				message,
				authorize.Response{},
			)
		})
	}
}
