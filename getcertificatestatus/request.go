package getcertificatestatus

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a GetCertificateStatusRequest message
// (section 1.26.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// OcspRequestData is ocspRequestData, [types.OCSPRequestDataType], 1..1.
	// Spec: "Required. Indicates the certificate of which the status is
	// requested."
	OcspRequestData types.OCSPRequestDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetCertificateStatusRequest message. Spec: "This
// contains the field definition of the GetCertificateStatusRequest PDU sent by
// the Charging Station to the CSMS."
//
// Fields: ocspRequestData ([types.OCSPRequestDataType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.26.1
// GetCertificateStatusRequest.
type Request struct {
	ocspRequestData types.OCSPRequestDataType
	customData      *types.CustomDataType
}

// NewRequest returns the GetCertificateStatusRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - ocspRequestData: a value built by [types.NewOCSPRequestDataType], not
//     the zero value OCSPRequestDataType{}, which breaks the rules of its
//     type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Class(
			"ocspRequestData",
			fields.OcspRequestData,
			types.NewOCSPRequestDataType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		ocspRequestData: fields.OcspRequestData,
		customData:      clone.Pointer(fields.CustomData),
	}, nil
}

// OcspRequestData returns ocspRequestData (section 1.26.1): "Indicates the
// certificate of which the status is requested."
func (r Request) OcspRequestData() types.OCSPRequestDataType {
	return r.ocspRequestData
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
