package getperiodiceventstream

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// ResponseFields holds the fields of a GetPeriodicEventStreamResponse message
// (section 1.35.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// ConstantStreamData is constantStreamData, [types.ConstantStreamDataType],
	// 0..*. Spec: "Optional. List of constant part of streams"
	ConstantStreamData []types.ConstantStreamDataType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 GetPeriodicEventStreamResponse message.
//
// Fields: constantStreamData ([types.ConstantStreamDataType], 0..*), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.35.2
// GetPeriodicEventStreamResponse.
type Response struct {
	constantStreamData []types.ConstantStreamDataType
	customData         *types.CustomDataType
}

// NewResponse returns the GetPeriodicEventStreamResponse message with the given
// fields. Section 1.35.2 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewResponse cannot fail and
// returns no error.
func NewResponse(fields ResponseFields) Response {
	return Response{
		constantStreamData: clone.Slice(fields.ConstantStreamData),
		customData:         clone.Pointer(fields.CustomData),
	}
}

// ConstantStreamData returns a copy of constantStreamData (section 1.35.2):
// "List of constant part of streams" It copies the list on each call: call it
// once and keep the result.
func (r Response) ConstantStreamData() []types.ConstantStreamDataType {
	return clone.Slice(r.constantStreamData)
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
