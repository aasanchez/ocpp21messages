package installcertificate

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// InstallCertificateRequest.
	requestSection = "Messages 1.41.1"
	// requestCertificateTypeRule is the description of certificateType in
	// section 1.41.1.
	requestCertificateTypeRule = "Required. Indicates the certificate type " +
		"that is sent."
)

// RequestFields holds the fields of an InstallCertificateRequest message
// (section 1.41.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// CertificateType is certificateType,
	// [types.InstallCertificateUseEnumType], 1..1. Spec: "Required. Indicates
	// the certificate type that is sent."
	CertificateType types.InstallCertificateUseEnumType
	// Certificate is certificate, string[0..10000], 1..1. Spec: "Required. A
	// PEM encoded X.509 certificate."
	Certificate types.String10000
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 InstallCertificateRequest message. Spec: "Used by the
// CSMS to request installation of a certificate on a Charging Station. Note:
// This message is not for installing a TLS client certificate in a charging
// station. The CertificateSignedRequest mechanism is used for that."
//
// Fields: certificateType ([types.InstallCertificateUseEnumType], 1..1),
// certificate (string[0..10000], 1..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.41.1
// InstallCertificateRequest.
type Request struct {
	certificateType types.InstallCertificateUseEnumType
	certificate     types.String10000
	customData      *types.CustomDataType
}

// NewRequest returns the InstallCertificateRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - certificateType: required, and a value of
//     [types.InstallCertificateUseEnumType] (section 3.53). The empty string
//     wraps [types.ErrEmptyValue].
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"certificateType",
			"InstallCertificateUseEnumType",
			fields.CertificateType,
			requestCertificateTypeRule,
			requestSection,
			"Enumerations 3.53",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		certificateType: fields.CertificateType,
		certificate:     fields.Certificate,
		customData:      clone.Pointer(fields.CustomData),
	}, nil
}

// CertificateType returns certificateType (section 1.41.1): "Indicates the
// certificate type that is sent."
func (r Request) CertificateType() types.InstallCertificateUseEnumType {
	return r.certificateType
}

// Certificate returns certificate (section 1.41.1): "A PEM encoded X.509
// certificate."
func (r Request) Certificate() types.String10000 {
	return r.certificate
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
