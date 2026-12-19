package certificatesigned

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a CertificateSignedRequest message (section
// 1.7.1). Build each field with its constructor in ocpp21types. Set an optional
// field to nil to leave it absent.
type RequestFields struct {
	// CertificateChain is certificateChain, string[0..10000], 1..1. Spec:
	// "Required. The signed PEM encoded X.509 certificate. This SHALL also
	// contain the necessary sub CA certificates, when applicable. The order of
	// the bundle follows the certificate chain, starting from the leaf
	// certificate. The Configuration Variable MaxCertificateChainSize can be
	// used to limit the maximum size of this field."
	CertificateChain types.String10000
	// CertificateType is certificateType,
	// [types.CertificateSigningUseEnumType], 0..1. Spec: "Optional. Indicates
	// the type of the signed certificate that is returned. When omitted the
	// certificate is used for both the 15118 connection (if implemented) and
	// the Charging Station to CSMS connection. This field is required when a
	// typeOfCertificate was included in the SignCertificateRequest that
	// requested this certificate to be signed AND both the 15118 connection and
	// the Charging Station connection are implemented."
	CertificateType *types.CertificateSigningUseEnumType
	// RequestId is requestId, integer, 0..1. Spec: "Optional. (2.1) RequestId
	// to correlate this message with the SignCertificateRequest."
	RequestId *types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 CertificateSignedRequest message. Spec: "This
// contains the field definition of the CertificateSignedRequest PDU sent by the
// CSMS to the Charging Station."
//
// Fields: certificateChain (string[0..10000], 1..1), certificateType
// ([types.CertificateSigningUseEnumType], 0..1), requestId (integer, 0..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.7.1
// CertificateSignedRequest.
type Request struct {
	certificateChain types.String10000
	certificateType  *types.CertificateSigningUseEnumType
	requestId        *types.Integer
	customData       *types.CustomDataType
}

// NewRequest returns the CertificateSignedRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - certificateType: a value of [types.CertificateSigningUseEnumType]
//     (section 3.10).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.OptionalEnum(
			"certificateType",
			"CertificateSigningUseEnumType",
			fields.CertificateType,
			"Enumerations 3.10",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		certificateChain: fields.CertificateChain,
		certificateType:  clone.Pointer(fields.CertificateType),
		requestId:        clone.Pointer(fields.RequestId),
		customData:       clone.Pointer(fields.CustomData),
	}, nil
}

// CertificateChain returns certificateChain (section 1.7.1): "The signed PEM
// encoded X.509 certificate. This SHALL also contain the necessary sub CA
// certificates, when applicable. The order of the bundle follows the
// certificate chain, starting from the leaf certificate. The Configuration
// Variable MaxCertificateChainSize can be used to limit the maximum size of
// this field."
func (r Request) CertificateChain() types.String10000 {
	return r.certificateChain
}

// CertificateType returns a copy of certificateType (section 1.7.1), or nil if
// the field is absent: "Indicates the type of the signed certificate that is
// returned. When omitted the certificate is used for both the 15118 connection
// (if implemented) and the Charging Station to CSMS connection. This field is
// required when a typeOfCertificate was included in the SignCertificateRequest
// that requested this certificate to be signed AND both the 15118 connection
// and the Charging Station connection are implemented."
func (r Request) CertificateType() *types.CertificateSigningUseEnumType {
	return clone.Pointer(r.certificateType)
}

// RequestId returns a copy of requestId (section 1.7.1), or nil if the field is
// absent: "(2.1) RequestId to correlate this message with the
// SignCertificateRequest."
func (r Request) RequestId() *types.Integer {
	return clone.Pointer(r.requestId)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
