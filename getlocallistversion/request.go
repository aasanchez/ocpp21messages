package getlocallistversion

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a GetLocalListVersionRequest message
// (section 1.32.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 GetLocalListVersionRequest message. Spec: "This
// contains the field definition of the GetLocalListVersionRequest PDU sent by
// the CSMS to the Charging Station. No fields are defined."
//
// Fields: customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.32.1
// GetLocalListVersionRequest.
type Request struct {
	customData *types.CustomDataType
}

// NewRequest returns the GetLocalListVersionRequest message with the given
// fields. Section 1.32.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		customData: clone.Pointer(fields.CustomData),
	}
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
