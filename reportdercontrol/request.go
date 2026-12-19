package reportdercontrol

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// ReportDERControlRequest.
	requestSection = "Messages 1.64.1"
	// requestFixedPFAbsorbMinItems is the least number of items of
	// fixedPFAbsorb (0..24).
	requestFixedPFAbsorbMinItems = 0
	// requestFixedPFAbsorbMaxItems is the largest number of items of
	// fixedPFAbsorb (0..24); 0 means no maximum.
	requestFixedPFAbsorbMaxItems = 24
	// requestFixedPFInjectMinItems is the least number of items of
	// fixedPFInject (0..24).
	requestFixedPFInjectMinItems = 0
	// requestFixedPFInjectMaxItems is the largest number of items of
	// fixedPFInject (0..24); 0 means no maximum.
	requestFixedPFInjectMaxItems = 24
	// requestFixedVarMinItems is the least number of items of fixedVar (0..24).
	requestFixedVarMinItems = 0
	// requestFixedVarMaxItems is the largest number of items of fixedVar
	// (0..24); 0 means no maximum.
	requestFixedVarMaxItems = 24
	// requestLimitMaxDischargeMinItems is the least number of items of
	// limitMaxDischarge (0..24).
	requestLimitMaxDischargeMinItems = 0
	// requestLimitMaxDischargeMaxItems is the largest number of items of
	// limitMaxDischarge (0..24); 0 means no maximum.
	requestLimitMaxDischargeMaxItems = 24
	// requestFreqDroopMinItems is the least number of items of freqDroop
	// (0..24).
	requestFreqDroopMinItems = 0
	// requestFreqDroopMaxItems is the largest number of items of freqDroop
	// (0..24); 0 means no maximum.
	requestFreqDroopMaxItems = 24
	// requestEnterServiceMinItems is the least number of items of enterService
	// (0..24).
	requestEnterServiceMinItems = 0
	// requestEnterServiceMaxItems is the largest number of items of
	// enterService (0..24); 0 means no maximum.
	requestEnterServiceMaxItems = 24
	// requestGradientMinItems is the least number of items of gradient (0..24).
	requestGradientMinItems = 0
	// requestGradientMaxItems is the largest number of items of gradient
	// (0..24); 0 means no maximum.
	requestGradientMaxItems = 24
	// requestCurveMinItems is the least number of items of curve (0..24).
	requestCurveMinItems = 0
	// requestCurveMaxItems is the largest number of items of curve (0..24); 0
	// means no maximum.
	requestCurveMaxItems = 24
	// requestFixedPFAbsorbRule is the description of fixedPFAbsorb in section
	// 1.64.1.
	requestFixedPFAbsorbRule = "Optional. Fixed power factor setpoint when " +
		"absorbing active power"
	// requestFixedPFInjectRule is the description of fixedPFInject in section
	// 1.64.1.
	requestFixedPFInjectRule = "Optional. Fixed power factor setpoint when " +
		"injecting active power"
	// requestFixedVarRule is the description of fixedVar in section 1.64.1.
	requestFixedVarRule = "Optional. Fixed reactive power setting"
	// requestLimitMaxDischargeRule is the description of limitMaxDischarge in
	// section 1.64.1.
	requestLimitMaxDischargeRule = "Optional. Limit maximum discharge as " +
		"percentage of rated capability"
	// requestFreqDroopRule is the description of freqDroop in section 1.64.1.
	requestFreqDroopRule = "Optional. Frequency-Watt parameterized mode"
	// requestEnterServiceRule is the description of enterService in section
	// 1.64.1.
	requestEnterServiceRule = "Optional. Enter service after trip parameters"
	// requestGradientRule is the description of gradient in section 1.64.1.
	requestGradientRule = "Optional. Gradient settings"
	// requestCurveRule is the description of curve in section 1.64.1.
	requestCurveRule = "Optional. Voltage/Frequency/Active/Reactive curve"
)

// RequestFields holds the fields of a ReportDERControlRequest message (section
// 1.64.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// RequestId is requestId, integer, 1..1. Spec: "Required. RequestId from
	// GetDERControlRequest."
	RequestId types.Integer
	// Tbc is tbc, boolean, 0..1. Spec: "Optional. To Be Continued. Default
	// value when omitted: false. False indicates that there are no further
	// messages as part of this report."
	Tbc *bool
	// FixedPFAbsorb is fixedPFAbsorb, [types.FixedPFGetType], 0..24. Spec:
	// "Optional. Fixed power factor setpoint when absorbing active power"
	FixedPFAbsorb []types.FixedPFGetType
	// FixedPFInject is fixedPFInject, [types.FixedPFGetType], 0..24. Spec:
	// "Optional. Fixed power factor setpoint when injecting active power"
	FixedPFInject []types.FixedPFGetType
	// FixedVar is fixedVar, [types.FixedVarGetType], 0..24. Spec: "Optional.
	// Fixed reactive power setting"
	FixedVar []types.FixedVarGetType
	// LimitMaxDischarge is limitMaxDischarge, [types.LimitMaxDischargeGetType],
	// 0..24. Spec: "Optional. Limit maximum discharge as percentage of rated
	// capability"
	LimitMaxDischarge []types.LimitMaxDischargeGetType
	// FreqDroop is freqDroop, [types.FreqDroopGetType], 0..24. Spec: "Optional.
	// Frequency-Watt parameterized mode"
	FreqDroop []types.FreqDroopGetType
	// EnterService is enterService, [types.EnterServiceGetType], 0..24. Spec:
	// "Optional. Enter service after trip parameters"
	EnterService []types.EnterServiceGetType
	// Gradient is gradient, [types.GradientGetType], 0..24. Spec: "Optional.
	// Gradient settings"
	Gradient []types.GradientGetType
	// Curve is curve, [types.DERCurveGetType], 0..24. Spec: "Optional.
	// Voltage/Frequency/Active/Reactive curve"
	Curve []types.DERCurveGetType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 ReportDERControlRequest message. Spec: "Reports DER
// controls requested by a GetDERControlRequest message. The report may consist
// of more than one message."
//
// Fields: requestId (integer, 1..1), tbc (boolean, 0..1), fixedPFAbsorb
// ([types.FixedPFGetType], 0..24), fixedPFInject ([types.FixedPFGetType],
// 0..24), fixedVar ([types.FixedVarGetType], 0..24), limitMaxDischarge
// ([types.LimitMaxDischargeGetType], 0..24), freqDroop
// ([types.FreqDroopGetType], 0..24), enterService ([types.EnterServiceGetType],
// 0..24), gradient ([types.GradientGetType], 0..24), curve
// ([types.DERCurveGetType], 0..24), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.64.1
// ReportDERControlRequest.
type Request struct {
	requestId         types.Integer
	tbc               *bool
	fixedPFAbsorb     []types.FixedPFGetType
	fixedPFInject     []types.FixedPFGetType
	fixedVar          []types.FixedVarGetType
	limitMaxDischarge []types.LimitMaxDischargeGetType
	freqDroop         []types.FreqDroopGetType
	enterService      []types.EnterServiceGetType
	gradient          []types.GradientGetType
	curve             []types.DERCurveGetType
	customData        *types.CustomDataType
}

// NewRequest returns the ReportDERControlRequest message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Request. Each
// Field is the path of the field in the message. The rules:
//   - fixedPFAbsorb: at most 24 items (0..24).
//   - fixedPFInject: at most 24 items (0..24).
//   - fixedVar: at most 24 items (0..24).
//   - fixedVar: a value built by [types.NewFixedVarGetType], not the zero
//     value FixedVarGetType{}, which breaks the rules of its type.
//   - limitMaxDischarge: at most 24 items (0..24).
//   - freqDroop: at most 24 items (0..24).
//   - enterService: at most 24 items (0..24).
//   - gradient: at most 24 items (0..24).
//   - curve: at most 24 items (0..24).
//   - curve: a value built by [types.NewDERCurveGetType], not the zero value
//     DERCurveGetType{}, which breaks the rules of its type.
//
// Each field type checks its own rules in its constructor in ocpp21types;
// NewRequest does not check them again.
//
//nolint:funlen,revive // One check for each rule of the message.
func NewRequest(fields RequestFields) (Request, error) {
	err := errors.Join(
		check.Items(
			"fixedPFAbsorb",
			"FixedPFGetType",
			requestFixedPFAbsorbRule,
			requestSection,
			len(fields.FixedPFAbsorb),
			requestFixedPFAbsorbMinItems,
			requestFixedPFAbsorbMaxItems,
		),
		check.Items(
			"fixedPFInject",
			"FixedPFGetType",
			requestFixedPFInjectRule,
			requestSection,
			len(fields.FixedPFInject),
			requestFixedPFInjectMinItems,
			requestFixedPFInjectMaxItems,
		),
		check.Items(
			"fixedVar",
			"FixedVarGetType",
			requestFixedVarRule,
			requestSection,
			len(fields.FixedVar),
			requestFixedVarMinItems,
			requestFixedVarMaxItems,
		),
		check.ClassItems(
			"fixedVar",
			fields.FixedVar,
			types.NewFixedVarGetType,
		),
		check.Items(
			"limitMaxDischarge",
			"LimitMaxDischargeGetType",
			requestLimitMaxDischargeRule,
			requestSection,
			len(fields.LimitMaxDischarge),
			requestLimitMaxDischargeMinItems,
			requestLimitMaxDischargeMaxItems,
		),
		check.Items(
			"freqDroop",
			"FreqDroopGetType",
			requestFreqDroopRule,
			requestSection,
			len(fields.FreqDroop),
			requestFreqDroopMinItems,
			requestFreqDroopMaxItems,
		),
		check.Items(
			"enterService",
			"EnterServiceGetType",
			requestEnterServiceRule,
			requestSection,
			len(fields.EnterService),
			requestEnterServiceMinItems,
			requestEnterServiceMaxItems,
		),
		check.Items(
			"gradient",
			"GradientGetType",
			requestGradientRule,
			requestSection,
			len(fields.Gradient),
			requestGradientMinItems,
			requestGradientMaxItems,
		),
		check.Items(
			"curve",
			"DERCurveGetType",
			requestCurveRule,
			requestSection,
			len(fields.Curve),
			requestCurveMinItems,
			requestCurveMaxItems,
		),
		check.ClassItems(
			"curve",
			fields.Curve,
			types.NewDERCurveGetType,
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		requestId:         fields.RequestId,
		tbc:               clone.Pointer(fields.Tbc),
		fixedPFAbsorb:     clone.Slice(fields.FixedPFAbsorb),
		fixedPFInject:     clone.Slice(fields.FixedPFInject),
		fixedVar:          clone.Slice(fields.FixedVar),
		limitMaxDischarge: clone.Slice(fields.LimitMaxDischarge),
		freqDroop:         clone.Slice(fields.FreqDroop),
		enterService:      clone.Slice(fields.EnterService),
		gradient:          clone.Slice(fields.Gradient),
		curve:             clone.Slice(fields.Curve),
		customData:        clone.Pointer(fields.CustomData),
	}, nil
}

// RequestId returns requestId (section 1.64.1): "RequestId from
// GetDERControlRequest."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// Tbc returns a copy of tbc (section 1.64.1), or nil if the field is absent:
// "To Be Continued. Default value when omitted: false. False indicates that
// there are no further messages as part of this report."
func (r Request) Tbc() *bool {
	return clone.Pointer(r.tbc)
}

// FixedPFAbsorb returns a copy of fixedPFAbsorb (section 1.64.1): "Fixed power
// factor setpoint when absorbing active power" It copies the list on each call:
// call it once and keep the result.
func (r Request) FixedPFAbsorb() []types.FixedPFGetType {
	return clone.Slice(r.fixedPFAbsorb)
}

// FixedPFInject returns a copy of fixedPFInject (section 1.64.1): "Fixed power
// factor setpoint when injecting active power" It copies the list on each call:
// call it once and keep the result.
func (r Request) FixedPFInject() []types.FixedPFGetType {
	return clone.Slice(r.fixedPFInject)
}

// FixedVar returns a copy of fixedVar (section 1.64.1): "Fixed reactive power
// setting" It copies the list on each call: call it once and keep the result.
func (r Request) FixedVar() []types.FixedVarGetType {
	return clone.Slice(r.fixedVar)
}

// LimitMaxDischarge returns a copy of limitMaxDischarge (section 1.64.1):
// "Limit maximum discharge as percentage of rated capability" It copies the
// list on each call: call it once and keep the result.
func (r Request) LimitMaxDischarge() []types.LimitMaxDischargeGetType {
	return clone.Slice(r.limitMaxDischarge)
}

// FreqDroop returns a copy of freqDroop (section 1.64.1): "Frequency-Watt
// parameterized mode" It copies the list on each call: call it once and keep
// the result.
func (r Request) FreqDroop() []types.FreqDroopGetType {
	return clone.Slice(r.freqDroop)
}

// EnterService returns a copy of enterService (section 1.64.1): "Enter service
// after trip parameters" It copies the list on each call: call it once and keep
// the result.
func (r Request) EnterService() []types.EnterServiceGetType {
	return clone.Slice(r.enterService)
}

// Gradient returns a copy of gradient (section 1.64.1): "Gradient settings" It
// copies the list on each call: call it once and keep the result.
func (r Request) Gradient() []types.GradientGetType {
	return clone.Slice(r.gradient)
}

// Curve returns a copy of curve (section 1.64.1):
// "Voltage/Frequency/Active/Reactive curve" It copies the list on each call:
// call it once and keep the result.
func (r Request) Curve() []types.DERCurveGetType {
	return clone.Slice(r.curve)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
