package costupdated

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// ResponseFields holds the fields of a CostUpdatedResponse message (section
// 1.18.2). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type ResponseFields struct {
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 CostUpdatedResponse message. Spec: "This contains
// the field definition of the CostUpdatedResponse PDU sent by the Charging
// Station to the CSMS in response to CostUpdatedRequest. No fields are
// defined."
//
// Fields: customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.18.2
// CostUpdatedResponse.
type Response struct {
	customData *types.CustomDataType
}

// NewResponse returns the CostUpdatedResponse message with the given fields.
// Section 1.18.2 states no rule beyond the rules of the field types, which
// their constructors in ocpp21types check, so NewResponse cannot fail and
// returns no error.
func NewResponse(fields ResponseFields) Response {
	return Response{
		customData: clone.Pointer(fields.CustomData),
	}
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
