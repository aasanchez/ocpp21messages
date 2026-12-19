package reservenow

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines ReserveNowRequest.
	requestSection = "Messages 1.69.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestIdMin is the smallest value of id (integer, 0 <= val).
	requestIdMin = 0
	// requestEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	requestEvseIdMin = 0
)

// RequestFields holds the fields of a ReserveNowRequest message (section
// 1.69.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// Id is id, integer, 0 <= val, 1..1. Spec: "Required. Id of reservation."
	Id types.Integer
	// ExpiryDateTime is expiryDateTime, dateTime, 1..1. Spec: "Required. Date
	// and time at which the reservation expires."
	ExpiryDateTime types.DateTime
	// ConnectorType is connectorType, string[0..20], 0..1. Spec: "Optional.
	// This field specifies the connector type. Values defined in Appendix as
	// ConnectorEnumStringType."
	ConnectorType *types.String20
	// EvseId is evseId, integer, 0 <= val, 0..1. Spec: "Optional. This contains
	// ID of the evse to be reserved."
	EvseId *types.Integer
	// IdToken is idToken, [types.IdTokenType], 1..1. Spec: "Required. The
	// identifier for which the reservation is made."
	IdToken types.IdTokenType
	// GroupIdToken is groupIdToken, [types.IdTokenType], 0..1. Spec: "Optional.
	// The group identifier for which the reservation is made."
	GroupIdToken *types.IdTokenType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 ReserveNowRequest message. Spec: "This contains the
// field definition of the ReserveNowRequest PDU sent by the CSMS to the
// Charging Station."
//
// Fields: id (integer, 0 <= val, 1..1), expiryDateTime (dateTime, 1..1),
// connectorType (string[0..20], 0..1), evseId (integer, 0 <= val, 0..1),
// idToken ([types.IdTokenType], 1..1), groupIdToken ([types.IdTokenType],
// 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.69.1 ReserveNowRequest.
type Request struct {
	id             types.Integer
	expiryDateTime types.DateTime
	connectorType  *types.String20
	evseId         *types.Integer
	idToken        types.IdTokenType
	groupIdToken   *types.IdTokenType
	customData     *types.CustomDataType
}

// NewRequest returns the ReserveNowRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - id: integer, 0 <= val.
//   - evseId: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"id",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.Id,
			requestIdMin,
			math.MaxInt32,
		),
		check.OptionalInteger(
			"evseId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.EvseId,
			requestEvseIdMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		id:             fields.Id,
		expiryDateTime: fields.ExpiryDateTime,
		connectorType:  clone.Pointer(fields.ConnectorType),
		evseId:         clone.Pointer(fields.EvseId),
		idToken:        fields.IdToken,
		groupIdToken:   clone.Pointer(fields.GroupIdToken),
		customData:     clone.Pointer(fields.CustomData),
	}, nil
}

// Id returns id (section 1.69.1): "Id of reservation."
func (r Request) Id() types.Integer {
	return r.id
}

// ExpiryDateTime returns expiryDateTime (section 1.69.1): "Date and time at
// which the reservation expires."
func (r Request) ExpiryDateTime() types.DateTime {
	return r.expiryDateTime
}

// ConnectorType returns a copy of connectorType (section 1.69.1), or nil if the
// field is absent: "This field specifies the connector type. Values defined in
// Appendix as ConnectorEnumStringType."
func (r Request) ConnectorType() *types.String20 {
	return clone.Pointer(r.connectorType)
}

// EvseId returns a copy of evseId (section 1.69.1), or nil if the field is
// absent: "This contains ID of the evse to be reserved."
func (r Request) EvseId() *types.Integer {
	return clone.Pointer(r.evseId)
}

// IdToken returns idToken (section 1.69.1): "The identifier for which the
// reservation is made."
func (r Request) IdToken() types.IdTokenType {
	return r.idToken
}

// GroupIdToken returns a copy of groupIdToken (section 1.69.1), or nil if the
// field is absent: "The group identifier for which the reservation is made."
func (r Request) GroupIdToken() *types.IdTokenType {
	return clone.Pointer(r.groupIdToken)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
