package deletecertificate

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a DeleteCertificateRequest message (section
// 1.21.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// CertificateHashData is certificateHashData,
	// [types.CertificateHashDataType], 1..1. Spec: "Required. Indicates the
	// certificate of which deletion is requested."
	CertificateHashData types.CertificateHashDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 DeleteCertificateRequest message. Spec: "Used by the
// CSMS to request deletion of an installed certificate on a Charging Station."
//
// Fields: certificateHashData ([types.CertificateHashDataType], 1..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.21.1
// DeleteCertificateRequest.
type Request struct {
	certificateHashData types.CertificateHashDataType
	customData          *types.CustomDataType
}

// NewRequest returns the DeleteCertificateRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - certificateHashData: a value built by
//     [types.NewCertificateHashDataType], not the zero value
//     CertificateHashDataType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Class(
			"certificateHashData",
			fields.CertificateHashData,
			types.NewCertificateHashDataType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		certificateHashData: fields.CertificateHashData,
		customData:          clone.Pointer(fields.CustomData),
	}, nil
}

// CertificateHashData returns certificateHashData (section 1.21.1): "Indicates
// the certificate of which deletion is requested."
func (r Request) CertificateHashData() types.CertificateHashDataType {
	return r.certificateHashData
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
