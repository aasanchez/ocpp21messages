package getlocallistversion

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// ResponseFields holds the fields of a GetLocalListVersionResponse message
// (section 1.32.2). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type ResponseFields struct {
	// VersionNumber is versionNumber, integer, 1..1. Spec: "Required. This
	// contains the current version number of the local authorization list in
	// the Charging Station."
	VersionNumber types.Integer
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Response is the OCPP 2.1 GetLocalListVersionResponse message. Spec: "This
// contains the field definition of the GetLocalListVersionResponse PDU sent by
// the Charging Station to CSMS in response to a GetLocalListVersionRequest."
//
// Fields: versionNumber (integer, 1..1), customData ([types.CustomDataType],
// 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.32.2
// GetLocalListVersionResponse.
type Response struct {
	versionNumber types.Integer
	customData    *types.CustomDataType
}

// NewResponse returns the GetLocalListVersionResponse message with the given
// fields. Section 1.32.2 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewResponse cannot fail and
// returns no error.
func NewResponse(fields ResponseFields) Response {
	return Response{
		versionNumber: fields.VersionNumber,
		customData:    clone.Pointer(fields.CustomData),
	}
}

// VersionNumber returns versionNumber (section 1.32.2): "This contains the
// current version number of the local authorization list in the Charging
// Station."
func (r Response) VersionNumber() types.Integer {
	return r.versionNumber
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Response) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
