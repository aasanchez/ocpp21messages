package unlockconnector

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// UnlockConnectorRequest.
	requestSection = "Messages 1.86.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	requestEvseIdMin = 0
	// requestConnectorIdMin is the smallest value of connectorId (integer, 0 <=
	// val).
	requestConnectorIdMin = 0
)

// RequestFields holds the fields of an UnlockConnectorRequest message (section
// 1.86.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// EvseId is evseId, integer, 0 <= val, 1..1. Spec: "Required. This contains
	// the identifier of the EVSE for which a connector needs to be unlocked."
	EvseId types.Integer
	// ConnectorId is connectorId, integer, 0 <= val, 1..1. Spec: "Required.
	// This contains the identifier of the connector that needs to be unlocked."
	ConnectorId types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 UnlockConnectorRequest message. Spec: "This contains
// the field definition of the UnlockConnectorRequest PDU sent by the CSMS to
// the Charging Station."
//
// Fields: evseId (integer, 0 <= val, 1..1), connectorId (integer, 0 <= val,
// 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.86.1
// UnlockConnectorRequest.
type Request struct {
	evseId      types.Integer
	connectorId types.Integer
	customData  *types.CustomDataType
}

// NewRequest returns the UnlockConnectorRequest message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Request. Each
// Field is the path of the field in the message. The rules:
//   - evseId: integer, 0 <= val.
//   - connectorId: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Integer(
			"evseId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.EvseId,
			requestEvseIdMin,
			math.MaxInt32,
		),
		check.Integer(
			"connectorId",
			requestNonNegativeType,
			requestNonNegativeRule,
			requestSection,
			fields.ConnectorId,
			requestConnectorIdMin,
			math.MaxInt32,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		evseId:      fields.EvseId,
		connectorId: fields.ConnectorId,
		customData:  clone.Pointer(fields.CustomData),
	}, nil
}

// EvseId returns evseId (section 1.86.1): "This contains the identifier of the
// EVSE for which a connector needs to be unlocked."
func (r Request) EvseId() types.Integer {
	return r.evseId
}

// ConnectorId returns connectorId (section 1.86.1): "This contains the
// identifier of the connector that needs to be unlocked."
func (r Request) ConnectorId() types.Integer {
	return r.connectorId
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
