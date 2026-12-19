package vatnumbervalidation

import (
	"errors"
	"math"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// VatNumberValidationRequest.
	requestSection = "Messages 1.91.1"
	// requestNonNegativeType is an integer field type as the spec writes it.
	requestNonNegativeType = "integer, 0 <= val"
	// requestNonNegativeRule is the range of a requestNonNegativeType field.
	requestNonNegativeRule = "0 <= val"
	// requestEvseIdMin is the smallest value of evseId (integer, 0 <= val).
	requestEvseIdMin = 0
)

// RequestFields holds the fields of a VatNumberValidationRequest message
// (section 1.91.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// VatNumber is vatNumber, string[0..20], 1..1. Spec: "Required. VAT number
	// to check."
	VatNumber types.String20
	// EvseId is evseId, integer, 0 <= val, 0..1. Spec: "Optional. EVSE id for
	// which check is done"
	EvseId *types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 VatNumberValidationRequest message.
//
// Fields: vatNumber (string[0..20], 1..1), evseId (integer, 0 <= val, 0..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.91.1
// VatNumberValidationRequest.
type Request struct {
	vatNumber  types.String20
	evseId     *types.Integer
	customData *types.CustomDataType
}

// NewRequest returns the VatNumberValidationRequest message with the given
// fields. It returns an error that joins one [*types.ValidationError] for each
// rule that fails (see [types.ValidationErrors]), and then the zero Request.
// Each Field is the path of the field in the message. The rules:
//   - evseId: integer, 0 <= val.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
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
		vatNumber:  fields.VatNumber,
		evseId:     clone.Pointer(fields.EvseId),
		customData: clone.Pointer(fields.CustomData),
	}, nil
}

// VatNumber returns vatNumber (section 1.91.1): "VAT number to check."
func (r Request) VatNumber() types.String20 {
	return r.vatNumber
}

// EvseId returns a copy of evseId (section 1.91.1), or nil if the field is
// absent: "EVSE id for which check is done"
func (r Request) EvseId() *types.Integer {
	return clone.Pointer(r.evseId)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
