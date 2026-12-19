package afrrsignal

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of an AFRRSignalRequest message (section
// 1.2.1). Build each field with its constructor in ocpp21types. Set an optional
// field to nil to leave it absent.
type RequestFields struct {
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Time when signal
	// becomes active."
	Timestamp types.DateTime
	// Signal is signal, integer, 1..1. Spec: "Required. Value of signal in
	// v2xSignalWattCurve."
	Signal types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 AFRRSignalRequest message. Spec: "(2.1) This message
// passes an aFRR signal on to the charging station. Charging station uses the
// value of signal to select a matching power value from the v2xSignalWattCurve
// in the ChargingSchedulePeriod."
//
// Fields: timestamp (dateTime, 1..1), signal (integer, 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.2.1 AFRRSignalRequest.
type Request struct {
	timestamp  types.DateTime
	signal     types.Integer
	customData *types.CustomDataType
}

// NewRequest returns the AFRRSignalRequest message with the given fields.
// Section 1.2.1 states no rule beyond the rules of the field types, which their
// constructors in ocpp21types check, so NewRequest cannot fail and returns no
// error.
func NewRequest(fields RequestFields) Request {
	return Request{
		timestamp:  fields.Timestamp,
		signal:     fields.Signal,
		customData: clone.Pointer(fields.CustomData),
	}
}

// Timestamp returns timestamp (section 1.2.1): "Time when signal becomes
// active."
func (r Request) Timestamp() types.DateTime {
	return r.timestamp
}

// Signal returns signal (section 1.2.1): "Value of signal in
// v2xSignalWattCurve."
func (r Request) Signal() types.Integer {
	return r.signal
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
