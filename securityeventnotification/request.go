package securityeventnotification

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a SecurityEventNotificationRequest message
// (section 1.71.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Type is type, string[0..50], 1..1. Spec: "Required. Type of the security
	// event. This value should be taken from the Security events list."
	Type types.String50
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Date and time at
	// which the event occurred."
	Timestamp types.DateTime
	// TechInfo is techInfo, string[0..255], 0..1. Spec: "Optional. Additional
	// information about the occurred security event."
	TechInfo *types.String255
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 SecurityEventNotificationRequest message. Spec: "Sent
// by the Charging Station to the CSMS in case of a security event."
//
// Fields: type (string[0..50], 1..1), timestamp (dateTime, 1..1), techInfo
// (string[0..255], 0..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.71.1
// SecurityEventNotificationRequest.
type Request struct {
	typ        types.String50
	timestamp  types.DateTime
	techInfo   *types.String255
	customData *types.CustomDataType
}

// NewRequest returns the SecurityEventNotificationRequest message with the
// given fields. Section 1.71.1 states no rule beyond the rules of the field
// types, which their constructors in ocpp21types check, so NewRequest cannot
// fail and returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		typ:        fields.Type,
		timestamp:  fields.Timestamp,
		techInfo:   clone.Pointer(fields.TechInfo),
		customData: clone.Pointer(fields.CustomData),
	}
}

// Type returns type (section 1.71.1): "Type of the security event. This value
// should be taken from the Security events list."
func (r Request) Type() types.String50 {
	return r.typ
}

// Timestamp returns timestamp (section 1.71.1): "Date and time at which the
// event occurred."
func (r Request) Timestamp() types.DateTime {
	return r.timestamp
}

// TechInfo returns a copy of techInfo (section 1.71.1), or nil if the field is
// absent: "Additional information about the occurred security event."
func (r Request) TechInfo() *types.String255 {
	return clone.Pointer(r.techInfo)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
