package reset

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines ResetRequest.
	requestSection = "Messages 1.70.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	requestEvseIdMin = 0
	// requestTypeRule is the description of type in section 1.70.1.
	requestTypeRule = "Required. This contains the type of reset that the " +
		"Charging Station or EVSE should perform."
)

// RequestFields holds the fields of a ResetRequest message (section 1.70.1).
// Build each field with its constructor in ocpp21types. Set an optional field
// to nil to leave it absent.
type RequestFields struct {
	// Type is type, [types.ResetEnumType], 1..1. Spec: "Required. This contains
	// the type of reset that the Charging Station or EVSE should perform."
	Type types.ResetEnumType
	// EvseId is evseId, integer, 0 <= val, 0..1. Spec: "Optional. This contains
	// the ID of a specific EVSE that needs to be reset, instead of the entire
	// Charging Station."
	EvseId *types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 ResetRequest message. Spec: "This contains the field
// definition of the ResetRequest PDU sent by the CSMS to the Charging Station."
//
// Fields: type ([types.ResetEnumType], 1..1), evseId (integer, 0 <= val, 0..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.70.1 ResetRequest.
type Request struct {
	typ        types.ResetEnumType
	evseId     *types.Integer
	customData *types.CustomDataType
}

// NewRequest returns the ResetRequest message with the given fields. It returns
// an error that joins one [*types.ValidationError] for each rule that fails
// (see [types.ValidationErrors]), and then the zero Request. Each Field is the
// path of the field in the message. The rules:
//   - type: required, and a value of [types.ResetEnumType] (section 3.90). The
//     empty string wraps [types.ErrEmptyValue].
//   - evseId: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"type",
			"ResetEnumType",
			fields.Type,
			requestTypeRule,
			requestSection,
			"Enumerations 3.90",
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
		typ:        fields.Type,
		evseId:     clone.Pointer(fields.EvseId),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// Type returns type (section 1.70.1): "This contains the type of reset that the
// Charging Station or EVSE should perform."
func (r Request) Type() types.ResetEnumType {
	return r.typ
}

// EvseId returns a copy of evseId (section 1.70.1), or nil if the field is
// absent: "This contains the ID of a specific EVSE that needs to be reset,
// instead of the entire Charging Station."
func (r Request) EvseId() *types.Integer {
	return clone.Pointer(r.evseId)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
