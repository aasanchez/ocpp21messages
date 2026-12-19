package setdercontrol

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// SetDERControlRequest.
	requestSection = "Messages 1.75.1"
	// requestControlTypeRule is the description of controlType in section
	// 1.75.1.
	requestControlTypeRule = "Required. Type of control. Determines which " +
		"setting field below is used."
)

// RequestFields holds the fields of a SetDERControlRequest message (section
// 1.75.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// IsDefault is isDefault, boolean, 1..1. Spec: "Required. True if this is a
	// default DER control"
	IsDefault bool
	// ControlId is controlId, identifierString[0..36], 1..1. Spec: "Required.
	// Unique id of this control, e.g. UUID"
	ControlId types.IdentifierString36
	// ControlType is controlType, [types.DERControlEnumType], 1..1. Spec:
	// "Required. Type of control. Determines which setting field below is
	// used."
	ControlType types.DERControlEnumType
	// Curve is curve, [types.DERCurveType], 0..1. Spec: "Optional.
	// Voltage/Frequency/Active/Reactive curve"
	Curve *types.DERCurveType
	// FixedPFAbsorb is fixedPFAbsorb, [types.FixedPFType], 0..1. Spec:
	// "Optional. Fixed power factor setpoint when absorbing active power"
	FixedPFAbsorb *types.FixedPFType
	// FixedPFInject is fixedPFInject, [types.FixedPFType], 0..1. Spec:
	// "Optional. Fixed power factor setpoint when injecting active power"
	FixedPFInject *types.FixedPFType
	// FixedVar is fixedVar, [types.FixedVarType], 0..1. Spec: "Optional. Fixed
	// reactive power"
	FixedVar *types.FixedVarType
	// LimitMaxDischarge is limitMaxDischarge, [types.LimitMaxDischargeType],
	// 0..1. Spec: "Optional. Limit maximum discharge as percentage of rated
	// capability"
	LimitMaxDischarge *types.LimitMaxDischargeType
	// FreqDroop is freqDroop, [types.FreqDroopType], 0..1. Spec: "Optional.
	// Frequency-Watt parameterized mode"
	FreqDroop *types.FreqDroopType
	// EnterService is enterService, [types.EnterServiceType], 0..1. Spec:
	// "Optional. Enter service after trip parameters (default control only)"
	EnterService *types.EnterServiceType
	// Gradient is gradient, [types.GradientType], 0..1. Spec: "Optional.
	// Gradient (default ramp rate) settings (default control only)"
	Gradient *types.GradientType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 SetDERControlRequest message.
//
// Fields: isDefault (boolean, 1..1), controlId (identifierString[0..36], 1..1),
// controlType ([types.DERControlEnumType], 1..1), curve ([types.DERCurveType],
// 0..1), fixedPFAbsorb ([types.FixedPFType], 0..1), fixedPFInject
// ([types.FixedPFType], 0..1), fixedVar ([types.FixedVarType], 0..1),
// limitMaxDischarge ([types.LimitMaxDischargeType], 0..1), freqDroop
// ([types.FreqDroopType], 0..1), enterService ([types.EnterServiceType], 0..1),
// gradient ([types.GradientType], 0..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.75.1
// SetDERControlRequest.
type Request struct {
	isDefault         bool
	controlId         types.IdentifierString36
	controlType       types.DERControlEnumType
	curve             *types.DERCurveType
	fixedPFAbsorb     *types.FixedPFType
	fixedPFInject     *types.FixedPFType
	fixedVar          *types.FixedVarType
	limitMaxDischarge *types.LimitMaxDischargeType
	freqDroop         *types.FreqDroopType
	enterService      *types.EnterServiceType
	gradient          *types.GradientType
	customData        *types.CustomDataType
}

// NewRequest returns the SetDERControlRequest message with the given fields. It
// returns an error that joins one [*types.ValidationError] for each rule that
// fails (see [types.ValidationErrors]), and then the zero Request. Each Field
// is the path of the field in the message. The rules:
//   - controlType: required, and a value of [types.DERControlEnumType]
//     (section 3.33). The empty string wraps [types.ErrEmptyValue].
//   - curve: a value built by [types.NewDERCurveType], not the zero value
//     DERCurveType{}, which breaks the rules of its type.
//   - fixedVar: a value built by [types.NewFixedVarType], not the zero value
//     FixedVarType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.RequiredEnum(
			"controlType",
			"DERControlEnumType",
			fields.ControlType,
			requestControlTypeRule,
			requestSection,
			"Enumerations 3.33",
		),
		check.OptionalClass(
			"curve",
			fields.Curve,
			types.NewDERCurveType,
		),
		check.OptionalClass(
			"fixedVar",
			fields.FixedVar,
			types.NewFixedVarType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		isDefault:         fields.IsDefault,
		controlId:         fields.ControlId,
		controlType:       fields.ControlType,
		curve:             clone.Pointer(fields.Curve),
		fixedPFAbsorb:     clone.Pointer(fields.FixedPFAbsorb),
		fixedPFInject:     clone.Pointer(fields.FixedPFInject),
		fixedVar:          clone.Pointer(fields.FixedVar),
		limitMaxDischarge: clone.Pointer(fields.LimitMaxDischarge),
		freqDroop:         clone.Pointer(fields.FreqDroop),
		enterService:      clone.Pointer(fields.EnterService),
		gradient:          clone.Pointer(fields.Gradient),
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// IsDefault returns isDefault (section 1.75.1): "True if this is a default DER
// control"
func (r Request) IsDefault() bool {
	return r.isDefault
}

// ControlId returns controlId (section 1.75.1): "Unique id of this control,
// e.g. UUID"
func (r Request) ControlId() types.IdentifierString36 {
	return r.controlId
}

// ControlType returns controlType (section 1.75.1): "Type of control.
// Determines which setting field below is used."
func (r Request) ControlType() types.DERControlEnumType {
	return r.controlType
}

// Curve returns a copy of curve (section 1.75.1), or nil if the field is
// absent: "Voltage/Frequency/Active/Reactive curve"
func (r Request) Curve() *types.DERCurveType {
	return clone.Pointer(r.curve)
}

// FixedPFAbsorb returns a copy of fixedPFAbsorb (section 1.75.1), or nil if the
// field is absent: "Fixed power factor setpoint when absorbing active power"
func (r Request) FixedPFAbsorb() *types.FixedPFType {
	return clone.Pointer(r.fixedPFAbsorb)
}

// FixedPFInject returns a copy of fixedPFInject (section 1.75.1), or nil if the
// field is absent: "Fixed power factor setpoint when injecting active power"
func (r Request) FixedPFInject() *types.FixedPFType {
	return clone.Pointer(r.fixedPFInject)
}

// FixedVar returns a copy of fixedVar (section 1.75.1), or nil if the field is
// absent: "Fixed reactive power"
func (r Request) FixedVar() *types.FixedVarType {
	return clone.Pointer(r.fixedVar)
}

// LimitMaxDischarge returns a copy of limitMaxDischarge (section 1.75.1), or
// nil if the field is absent: "Limit maximum discharge as percentage of rated
// capability"
func (r Request) LimitMaxDischarge() *types.LimitMaxDischargeType {
	return clone.Pointer(r.limitMaxDischarge)
}

// FreqDroop returns a copy of freqDroop (section 1.75.1), or nil if the field
// is absent: "Frequency-Watt parameterized mode"
func (r Request) FreqDroop() *types.FreqDroopType {
	return clone.Pointer(r.freqDroop)
}

// EnterService returns a copy of enterService (section 1.75.1), or nil if the
// field is absent: "Enter service after trip parameters (default control only)"
func (r Request) EnterService() *types.EnterServiceType {
	return clone.Pointer(r.enterService)
}

// Gradient returns a copy of gradient (section 1.75.1), or nil if the field is
// absent: "Gradient (default ramp rate) settings (default control only)"
func (r Request) Gradient() *types.GradientType {
	return clone.Pointer(r.gradient)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
