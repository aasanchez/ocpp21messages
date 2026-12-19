package authorize

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines AuthorizeRequest.
	requestSection = "Messages 1.3.1"
	// requestIso15118CertificateHashDataMinItems is the least number of items
	// of iso15118CertificateHashData (0..4).
	requestIso15118CertificateHashDataMinItems = 0
	// requestIso15118CertificateHashDataMaxItems is the largest number of items
	// of iso15118CertificateHashData (0..4); 0 means no maximum.
	requestIso15118CertificateHashDataMaxItems = 4
	// requestIso15118CertificateHashDataRule is the description of
	// iso15118CertificateHashData in section 1.3.1.
	requestIso15118CertificateHashDataRule = "Optional. Contains the " +
		"information needed to verify the EV Contract Certificate via OCSP. " +
		"Not needed if certificate is provided."
)

// RequestFields holds the fields of an AuthorizeRequest message (section
// 1.3.1). Build each field with its constructor in ocpp21types. Set an optional
// field to nil to leave it absent.
type RequestFields struct {
	// Certificate is certificate, string[0..10000], 0..1. Spec: "Optional.
	// (2.1) The X.509 certificate chain presented by EV and encoded in PEM
	// format. Order of certificates in chain is from leaf up to (but excluding)
	// root certificate. Only needed in case of central contract validation when
	// Charging Station cannot validate the contract certificate."
	Certificate *types.String10000
	// IdToken is idToken, [types.IdTokenType], 1..1. Spec: "Required. This
	// contains the identifier that needs to be authorized."
	IdToken types.IdTokenType
	// Iso15118CertificateHashData is iso15118CertificateHashData,
	// [types.OCSPRequestDataType], 0..4. Spec: "Optional. Contains the
	// information needed to verify the EV Contract Certificate via OCSP. Not
	// needed if certificate is provided."
	Iso15118CertificateHashData []types.OCSPRequestDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 AuthorizeRequest message. Spec: "This contains the
// field definition of the AuthorizeRequest PDU sent by the Charging Station to
// the CSMS."
//
// Fields: certificate (string[0..10000], 0..1), idToken ([types.IdTokenType],
// 1..1), iso15118CertificateHashData ([types.OCSPRequestDataType], 0..4),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.3.1 AuthorizeRequest.
type Request struct {
	certificate                 *types.String10000
	idToken                     types.IdTokenType
	iso15118CertificateHashData []types.OCSPRequestDataType
	customData                  *types.CustomDataType
}

// NewRequest returns the AuthorizeRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - iso15118CertificateHashData: at most 4 items (0..4).
//   - iso15118CertificateHashData: a value built by
//     [types.NewOCSPRequestDataType], not the zero value
//     OCSPRequestDataType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Items(
			"iso15118CertificateHashData",
			"OCSPRequestDataType",
			requestIso15118CertificateHashDataRule,
			requestSection,
			len(fields.Iso15118CertificateHashData),
			requestIso15118CertificateHashDataMinItems,
			requestIso15118CertificateHashDataMaxItems,
		),
		check.ClassItems(
			"iso15118CertificateHashData",
			fields.Iso15118CertificateHashData,
			types.NewOCSPRequestDataType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		certificate: clone.Pointer(fields.Certificate),
		idToken:     fields.IdToken,
		iso15118CertificateHashData: clone.Slice(
			fields.Iso15118CertificateHashData,
		),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Certificate returns a copy of certificate (section 1.3.1), or nil if the
// field is absent: "(2.1) The X.509 certificate chain presented by EV and
// encoded in PEM format. Order of certificates in chain is from leaf up to (but
// excluding) root certificate. Only needed in case of central contract
// validation when Charging Station cannot validate the contract certificate."
func (r Request) Certificate() *types.String10000 {
	return clone.Pointer(r.certificate)
}

// IdToken returns idToken (section 1.3.1): "This contains the identifier that
// needs to be authorized."
func (r Request) IdToken() types.IdTokenType {
	return r.idToken
}

// Iso15118CertificateHashData returns a copy of iso15118CertificateHashData
// (section 1.3.1): "Contains the information needed to verify the EV Contract
// Certificate via OCSP. Not needed if certificate is provided." It copies the
// list on each call: call it once and keep the result.
func (r Request) Iso15118CertificateHashData() []types.OCSPRequestDataType {
	return clone.Slice(r.iso15118CertificateHashData)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
