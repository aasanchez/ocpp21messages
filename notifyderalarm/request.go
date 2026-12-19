package notifyderalarm

import (
	"errors"

	"github.com/aasanchez/ocpp21messages/internal/check"
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

const (
	// requestSection is the section of Part 2 that defines
	// NotifyDERAlarmRequest.
	requestSection = "Messages 1.47.1"
	// requestControlTypeRule is the description of controlType in section
	// 1.47.1.
	requestControlTypeRule = "Required. Name of DER control, e.g. LFMustTrip"
)

// RequestFields holds the fields of a NotifyDERAlarmRequest message (section
// 1.47.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// ControlType is controlType, [types.DERControlEnumType], 1..1. Spec:
	// "Required. Name of DER control, e.g. LFMustTrip"
	ControlType types.DERControlEnumType
	// GridEventFault is gridEventFault, [types.GridEventFaultEnumType], 0..1.
	// Spec: "Optional. Type of grid event that caused this"
	GridEventFault *types.GridEventFaultEnumType
	// AlarmEnded is alarmEnded, boolean, 0..1. Spec: "Optional. True when error
	// condition has ended. Absent or false when alarm has started."
	AlarmEnded *bool
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Time of start or
	// end of alarm."
	Timestamp types.DateTime
	// ExtraInfo is extraInfo, string[0..200], 0..1. Spec: "Optional. Optional
	// info provided by EV."
	ExtraInfo *types.String200
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 NotifyDERAlarmRequest message.
//
// Fields: controlType ([types.DERControlEnumType], 1..1), gridEventFault
// ([types.GridEventFaultEnumType], 0..1), alarmEnded (boolean, 0..1), timestamp
// (dateTime, 1..1), extraInfo (string[0..200], 0..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.47.1
// NotifyDERAlarmRequest.
type Request struct {
	controlType    types.DERControlEnumType
	gridEventFault *types.GridEventFaultEnumType
	alarmEnded     *bool
	timestamp      types.DateTime
	extraInfo      *types.String200
	customData     *types.CustomDataType
}

// NewRequest returns the NotifyDERAlarmRequest message with the given fields.
// It returns an error that joins one [*types.ValidationError] for each rule
// that fails (see [types.ValidationErrors]), and then the zero Request. Each
// Field is the path of the field in the message. The rules:
//   - controlType: required, and a value of [types.DERControlEnumType]
//     (section 3.33). The empty string wraps [types.ErrEmptyValue].
//   - gridEventFault: a value of [types.GridEventFaultEnumType] (section
//     3.50).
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
		check.OptionalEnum(
			"gridEventFault",
			"GridEventFaultEnumType",
			fields.GridEventFault,
			"Enumerations 3.50",
		),
	)
	if err != nil {
		return Request{}, err
	}

	return Request{
		controlType:    fields.ControlType,
		gridEventFault: clone.Pointer(fields.GridEventFault),
		alarmEnded:     clone.Pointer(fields.AlarmEnded),
		timestamp:      fields.Timestamp,
		extraInfo:      clone.Pointer(fields.ExtraInfo),
		customData:     clone.Pointer(fields.CustomData),
	}, nil
}

// ControlType returns controlType (section 1.47.1): "Name of DER control, e.g.
// LFMustTrip"
func (r Request) ControlType() types.DERControlEnumType {
	return r.controlType
}

// GridEventFault returns a copy of gridEventFault (section 1.47.1), or nil if
// the field is absent: "Type of grid event that caused this"
func (r Request) GridEventFault() *types.GridEventFaultEnumType {
	return clone.Pointer(r.gridEventFault)
}

// AlarmEnded returns a copy of alarmEnded (section 1.47.1), or nil if the field
// is absent: "True when error condition has ended. Absent or false when alarm
// has started."
func (r Request) AlarmEnded() *bool {
	return clone.Pointer(r.alarmEnded)
}

// Timestamp returns timestamp (section 1.47.1): "Time of start or end of
// alarm."
func (r Request) Timestamp() types.DateTime {
	return r.timestamp
}

// ExtraInfo returns a copy of extraInfo (section 1.47.1), or nil if the field
// is absent: "Optional info provided by EV."
func (r Request) ExtraInfo() *types.String200 {
	return clone.Pointer(r.extraInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
