package customerinformation

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// CustomerInformationRequest.
	requestSection = "Messages 1.19.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestRequestIdMin is the smallest value of requestId (integer, 0 <=
	// val).
	requestRequestIdMin = 0
)

// RequestFields holds the fields of a CustomerInformationRequest message
// (section 1.19.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// RequestId is requestId, integer, 0 <= val, 1..1. Spec: "Required. The Id
	// of the request."
	RequestId types.Integer
	// Report is report, boolean, 1..1. Spec: "Required. Flag indicating whether
	// the Charging Station should return NotifyCustomerInformationRequest
	// messages containing information about the customer referred to."
	Report bool
	// Clear is clear, boolean, 1..1. Spec: "Required. Flag indicating whether
	// the Charging Station should clear all information about the customer
	// referred to."
	Clear bool
	// CustomerIdentifier is customerIdentifier, string[0..64], 0..1. Spec:
	// "Optional. A (e.g. vendor specific) identifier of the customer this
	// request refers to. This field contains a custom identifier other than
	// IdToken and Certificate. One of the possible identifiers
	// (customerIdentifier, customerIdToken or customerCertificate) should be in
	// the request message."
	CustomerIdentifier *types.String64
	// IdToken is idToken, [types.IdTokenType], 0..1. Spec: "Optional. The
	// IdToken of the customer this request refers to. One of the possible
	// identifiers (customerIdentifier, customerIdToken or customerCertificate)
	// should be in the request message."
	IdToken *types.IdTokenType
	// CustomerCertificate is customerCertificate,
	// [types.CertificateHashDataType], 0..1. Spec: "Optional. The Certificate
	// of the customer this request refers to. One of the possible identifiers
	// (customerIdentifier, customerIdToken or customerCertificate) should be in
	// the request message."
	CustomerCertificate *types.CertificateHashDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 CustomerInformationRequest message.
//
// Fields: requestId (integer, 0 <= val, 1..1), report (boolean, 1..1), clear
// (boolean, 1..1), customerIdentifier (string[0..64], 0..1), idToken
// ([types.IdTokenType], 0..1), customerCertificate
// ([types.CertificateHashDataType], 0..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.19.1
// CustomerInformationRequest.
type Request struct {
	requestId           types.Integer
	report              bool
	clear               bool
	customerIdentifier  *types.String64
	idToken             *types.IdTokenType
	customerCertificate *types.CertificateHashDataType
	customData          *types.CustomDataType
}

// NewRequest returns the CustomerInformationRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - requestId: integer, 0 <= val.
//   - customerCertificate: a value built by
//     [types.NewCertificateHashDataType], not the zero value
//     CertificateHashDataType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"requestId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.RequestId,
			requestRequestIdMin,
			math.MaxInt32,
		),
		check.OptionalClass(
			"customerCertificate",
			fields.CustomerCertificate,
			types.NewCertificateHashDataType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		requestId:           fields.RequestId,
		report:              fields.Report,
		clear:               fields.Clear,
		customerIdentifier:  clone.Pointer(fields.CustomerIdentifier),
		idToken:             clone.Pointer(fields.IdToken),
		customerCertificate: clone.Pointer(fields.CustomerCertificate),
		customData:          clone.Pointer(fields.CustomData),
	}, nil
}

// RequestId returns requestId (section 1.19.1): "The Id of the request."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// Report returns report (section 1.19.1): "Flag indicating whether the Charging
// Station should return NotifyCustomerInformationRequest messages containing
// information about the customer referred to."
func (r Request) Report() bool {
	return r.report
}

// Clear returns clear (section 1.19.1): "Flag indicating whether the Charging
// Station should clear all information about the customer referred to."
func (r Request) Clear() bool {
	return r.clear
}

// CustomerIdentifier returns a copy of customerIdentifier (section 1.19.1), or
// nil if the field is absent: "A (e.g. vendor specific) identifier of the
// customer this request refers to. This field contains a custom identifier
// other than IdToken and Certificate. One of the possible identifiers
// (customerIdentifier, customerIdToken or customerCertificate) should be in the
// request message."
func (r Request) CustomerIdentifier() *types.String64 {
	return clone.Pointer(r.customerIdentifier)
}

// IdToken returns a copy of idToken (section 1.19.1), or nil if the field is
// absent: "The IdToken of the customer this request refers to. One of the
// possible identifiers (customerIdentifier, customerIdToken or
// customerCertificate) should be in the request message."
func (r Request) IdToken() *types.IdTokenType {
	return clone.Pointer(r.idToken)
}

// CustomerCertificate returns a copy of customerCertificate (section 1.19.1),
// or nil if the field is absent: "The Certificate of the customer this request
// refers to. One of the possible identifiers (customerIdentifier,
// customerIdToken or customerCertificate) should be in the request message."
func (r Request) CustomerCertificate() *types.CertificateHashDataType {
	return clone.Pointer(r.customerCertificate)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
