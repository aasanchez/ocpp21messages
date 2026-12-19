package get15118evcertificate

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// Get15118EVCertificateRequest.
	requestSection = "Messages 1.23.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestMaximumContractCertificateChainsMin is the smallest value of
	// maximumContractCertificateChains (integer, 0 <= val).
	requestMaximumContractCertificateChainsMin = 0
	// requestPrioritizedEMAIDsMinItems is the least number of items of
	// prioritizedEMAIDs (0..8).
	requestPrioritizedEMAIDsMinItems = 0
	// requestPrioritizedEMAIDsMaxItems is the largest number of items of
	// prioritizedEMAIDs (0..8); 0 means no maximum.
	requestPrioritizedEMAIDsMaxItems = 8
	// requestActionRule is the description of action in section 1.23.1.
	requestActionRule = "Required. Defines whether certificate needs to be " +
		"installed or updated."
	// requestPrioritizedEMAIDsRule is the description of prioritizedEMAIDs in
	// section 1.23.1.
	requestPrioritizedEMAIDsRule = "Optional. (2.1) Absent during ISO " +
		"15118-2 session. Optional during ISO 15118-20 session. List of " +
		"EMAIDs for which contract certificates must be requested first, in " +
		"case there are more certificates than allowed by " +
		"maximumContractCertificateChains."
)

// RequestFields holds the fields of a Get15118EVCertificateRequest message
// (section 1.23.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Iso15118SchemaVersion is iso15118SchemaVersion, string[0..50], 1..1.
	// Spec: "Required. Schema version currently used for the 15118 session
	// between EV and Charging Station. Needed for parsing of the EXI stream by
	// the CSMS."
	Iso15118SchemaVersion types.String50
	// Action is action, [types.CertificateActionEnumType], 1..1. Spec:
	// "Required. Defines whether certificate needs to be installed or updated."
	Action types.CertificateActionEnumType
	// ExiRequest is exiRequest, string[0..11000], 1..1. Spec: "Required. (2.1)
	// Raw CertificateInstallationReq request from EV, Base64 encoded. Extended
	// to support ISO 15118-20 certificates. The minimum supported length is
	// 11000. If a longer exiRequest is supported, then the supported length
	// must be communicated in variable OCPPCommCtrlr.FieldLength[
	// 'Get15118EVCertificateRequest.exiRequest' ]."
	ExiRequest types.String11000
	// MaximumContractCertificateChains is maximumContractCertificateChains,
	// integer, 0 <= val, 0..1. Spec: "Optional. (2.1) Absent during ISO 15118-2
	// session. Required during ISO 15118-20 session. Maximum number of
	// contracts that EV wants to install."
	MaximumContractCertificateChains *types.Integer
	// PrioritizedEMAIDs is prioritizedEMAIDs, identifierString[0..255], 0..8.
	// Spec: "Optional. (2.1) Absent during ISO 15118-2 session. Optional during
	// ISO 15118-20 session. List of EMAIDs for which contract certificates must
	// be requested first, in case there are more certificates than allowed by
	// maximumContractCertificateChains."
	PrioritizedEMAIDs []types.IdentifierString255
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 Get15118EVCertificateRequest message. Spec: "This
// message is sent by the Charging Station to the CSMS if an ISO 15118 vehicle
// selects the service Certificate installation. NOTE: This message is based on
// CertificateInstallationReq Res from ISO 15118 2."
//
// Fields: iso15118SchemaVersion (string[0..50], 1..1), action
// ([types.CertificateActionEnumType], 1..1), exiRequest (string[0..11000],
// 1..1), maximumContractCertificateChains (integer, 0 <= val, 0..1),
// prioritizedEMAIDs (identifierString[0..255], 0..8), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.23.1
// Get15118EVCertificateRequest.
type Request struct {
	iso15118SchemaVersion            types.String50
	action                           types.CertificateActionEnumType
	exiRequest                       types.String11000
	maximumContractCertificateChains *types.Integer
	prioritizedEMAIDs                []types.IdentifierString255
	customData                       *types.CustomDataType
}

// NewRequest returns the Get15118EVCertificateRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - action: required, and a value of [types.CertificateActionEnumType]
//     (section 3.8). The empty string wraps [types.ErrEmptyValue].
//   - maximumContractCertificateChains: integer, 0 <= val.
//   - prioritizedEMAIDs: at most 8 items (0..8).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"action",
			"CertificateActionEnumType",
			fields.Action,
			requestActionRule,
			requestSection,
			"Enumerations 3.8",
		),
		check.OptionalInteger(
			"maximumContractCertificateChains",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.MaximumContractCertificateChains,
			requestMaximumContractCertificateChainsMin,
			math.MaxInt32,
		),
		check.Items(
			"prioritizedEMAIDs",
			"identifierString[0..255]",
			requestPrioritizedEMAIDsRule,
			requestSection,
			len(fields.PrioritizedEMAIDs),
			requestPrioritizedEMAIDsMinItems,
			requestPrioritizedEMAIDsMaxItems,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		iso15118SchemaVersion: fields.Iso15118SchemaVersion,
		action:                fields.Action,
		exiRequest:            fields.ExiRequest,
		maximumContractCertificateChains: clone.Pointer(
			fields.MaximumContractCertificateChains,
		),
		prioritizedEMAIDs: clone.Slice(fields.PrioritizedEMAIDs),
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// Iso15118SchemaVersion returns iso15118SchemaVersion (section 1.23.1): "Schema
// version currently used for the 15118 session between EV and Charging Station.
// Needed for parsing of the EXI stream by the CSMS."
func (r Request) Iso15118SchemaVersion() types.String50 {
	return r.iso15118SchemaVersion
}

// Action returns action (section 1.23.1): "Defines whether certificate needs to
// be installed or updated."
func (r Request) Action() types.CertificateActionEnumType {
	return r.action
}

// ExiRequest returns exiRequest (section 1.23.1): "(2.1) Raw
// CertificateInstallationReq request from EV, Base64 encoded. Extended to
// support ISO 15118-20 certificates. The minimum supported length is 11000. If
// a longer exiRequest is supported, then the supported length must be
// communicated in variable OCPPCommCtrlr.FieldLength[
// 'Get15118EVCertificateRequest.exiRequest' ]."
func (r Request) ExiRequest() types.String11000 {
	return r.exiRequest
}

// MaximumContractCertificateChains returns a copy of
// maximumContractCertificateChains (section 1.23.1), or nil if the field is
// absent: "(2.1) Absent during ISO 15118-2 session. Required during ISO
// 15118-20 session. Maximum number of contracts that EV wants to install."
func (r Request) MaximumContractCertificateChains() *types.Integer {
	return clone.Pointer(r.maximumContractCertificateChains)
}

// PrioritizedEMAIDs returns a copy of prioritizedEMAIDs (section 1.23.1):
// "(2.1) Absent during ISO 15118-2 session. Optional during ISO 15118-20
// session. List of EMAIDs for which contract certificates must be requested
// first, in case there are more certificates than allowed by
// maximumContractCertificateChains." It copies the list on each call: call it
// once and keep the result.
func (r Request) PrioritizedEMAIDs() []types.IdentifierString255 {
	return clone.Slice(r.prioritizedEMAIDs)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
