package openperiodiceventstream

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of an OpenPeriodicEventStreamRequest message
// (section 1.59.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// ConstantStreamData is constantStreamData, [types.ConstantStreamDataType],
	// 1..1. Spec: "Required. Constant part of stream data"
	ConstantStreamData types.ConstantStreamDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 OpenPeriodicEventStreamRequest message.
//
// Fields: constantStreamData ([types.ConstantStreamDataType], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.59.1
// OpenPeriodicEventStreamRequest.
type Request struct {
	constantStreamData types.ConstantStreamDataType
	customData         *types.CustomDataType
}

// NewRequest returns the OpenPeriodicEventStreamRequest message with the given
// fields. Section 1.59.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		constantStreamData: fields.ConstantStreamData,
		customData:         clone.Pointer(fields.CustomData),
	}
}

// ConstantStreamData returns constantStreamData (section 1.59.1): "Constant
// part of stream data"
func (r Request) ConstantStreamData() types.ConstantStreamDataType {
	return r.constantStreamData
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
