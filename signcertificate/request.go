package signcertificate

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a SignCertificateRequest message (section
// 1.82.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// Csr is csr, string[0..5500], 1..1. Spec: "Required. The Charging Station
	// SHALL send the public key in form of a Certificate Signing Request (CSR)
	// as described in RFC 2986 [22] and then PEM encoded, using the
	// SignCertificateRequest message."
	Csr types.String5500
	// CertificateType is certificateType,
	// [types.CertificateSigningUseEnumType], 0..1. Spec: "Optional. Indicates
	// the type of certificate that is to be signed. When omitted the
	// certificate is to be used for both the 15118 connection (if implemented)
	// and the Charging Station to CSMS connection."
	CertificateType *types.CertificateSigningUseEnumType
	// RequestId is requestId, integer, 0..1. Spec: "Optional. (2.1) RequestId
	// to match this message with the CertificateSignedRequest."
	RequestId *types.Integer
	// HashRootCertificate is hashRootCertificate,
	// [types.CertificateHashDataType], 0..1. Spec: "Optional. (2.1) The hash of
	// the root certificate to identify the PKI to use."
	HashRootCertificate *types.CertificateHashDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 SignCertificateRequest message. Spec: "Sent by the
// Charging Station to the CSMS to request that the Certificate Authority signs
// the public key into a certificate."
//
// Fields: csr (string[0..5500], 1..1), certificateType
// ([types.CertificateSigningUseEnumType], 0..1), requestId (integer, 0..1),
// hashRootCertificate ([types.CertificateHashDataType], 0..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.82.1
// SignCertificateRequest.
type Request struct {
	csr                 types.String5500
	certificateType     *types.CertificateSigningUseEnumType
	requestId           *types.Integer
	hashRootCertificate *types.CertificateHashDataType
	customData          *types.CustomDataType
}

// NewRequest returns the SignCertificateRequest message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Request. Each
// Field is the path of the field in the message. The rules:
//   - certificateType: a value of [types.CertificateSigningUseEnumType]
//     (section 3.10).
//   - hashRootCertificate: a value built by
//     [types.NewCertificateHashDataType], not the zero value
//     CertificateHashDataType{}, which breaks the rules of its type.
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
		check.OptionalClass(
			"hashRootCertificate",
			fields.HashRootCertificate,
			types.NewCertificateHashDataType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		csr:                 fields.Csr,
		certificateType:     clone.Pointer(fields.CertificateType),
		requestId:           clone.Pointer(fields.RequestId),
		hashRootCertificate: clone.Pointer(fields.HashRootCertificate),
		customData:          clone.Pointer(fields.CustomData),
	}, nil
}

// Csr returns csr (section 1.82.1): "The Charging Station SHALL send the public
// key in form of a Certificate Signing Request (CSR) as described in RFC 2986
// [22] and then PEM encoded, using the SignCertificateRequest message."
func (r Request) Csr() types.String5500 {
	return r.csr
}

// CertificateType returns a copy of certificateType (section 1.82.1), or nil if
// the field is absent: "Indicates the type of certificate that is to be signed.
// When omitted the certificate is to be used for both the 15118 connection (if
// implemented) and the Charging Station to CSMS connection."
func (r Request) CertificateType() *types.CertificateSigningUseEnumType {
	return clone.Pointer(r.certificateType)
}

// RequestId returns a copy of requestId (section 1.82.1), or nil if the field
// is absent: "(2.1) RequestId to match this message with the
// CertificateSignedRequest."
func (r Request) RequestId() *types.Integer {
	return clone.Pointer(r.requestId)
}

// HashRootCertificate returns a copy of hashRootCertificate (section 1.82.1),
// or nil if the field is absent: "(2.1) The hash of the root certificate to
// identify the PKI to use."
func (r Request) HashRootCertificate() *types.CertificateHashDataType {
	return clone.Pointer(r.hashRootCertificate)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
