package cleardercontrol

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a ClearDERControlRequest message (section
// 1.12.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// IsDefault is isDefault, boolean, 1..1. Spec: "Required. True: clearing
	// default DER controls. False: clearing scheduled controls."
	IsDefault bool
	// ControlType is controlType, [types.DERControlEnumType], 0..1. Spec:
	// "Optional. Name of control settings to clear. Not used when controlId is
	// provided."
	ControlType *types.DERControlEnumType
	// ControlId is controlId, identifierString[0..36], 0..1. Spec: "Optional.
	// Id of control setting to clear. When omitted all settings for controlType
	// are cleared."
	ControlId *types.IdentifierString36
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 ClearDERControlRequest message.
//
// Fields: isDefault (boolean, 1..1), controlType ([types.DERControlEnumType],
// 0..1), controlId (identifierString[0..36], 0..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.12.1
// ClearDERControlRequest.
type Request struct {
	isDefault   bool
	controlType *types.DERControlEnumType
	controlId   *types.IdentifierString36
	customData  *types.CustomDataType
}

// NewRequest returns the ClearDERControlRequest message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Request. Each
// Field is the path of the field in the message. The rules:
//   - controlType: a value of [types.DERControlEnumType] (section 3.33).
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.OptionalEnum(
			"controlType",
			"DERControlEnumType",
			fields.ControlType,
			"Enumerations 3.33",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		isDefault:   fields.IsDefault,
		controlType: clone.Pointer(fields.ControlType),
		controlId:   clone.Pointer(fields.ControlId),
		customData:  clone.Pointer(fields.CustomData),
	}, nil
}

// IsDefault returns isDefault (section 1.12.1): "True: clearing default DER
// controls. False: clearing scheduled controls."
func (r Request) IsDefault() bool {
	return r.isDefault
}

// ControlType returns a copy of controlType (section 1.12.1), or nil if the
// field is absent: "Name of control settings to clear. Not used when controlId
// is provided."
func (r Request) ControlType() *types.DERControlEnumType {
	return clone.Pointer(r.controlType)
}

// ControlId returns a copy of controlId (section 1.12.1), or nil if the field
// is absent: "Id of control setting to clear. When omitted all settings for
// controlType are cleared."
func (r Request) ControlId() *types.IdentifierString36 {
	return clone.Pointer(r.controlId)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
