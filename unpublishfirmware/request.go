package unpublishfirmware

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of an UnpublishFirmwareRequest message
// (section 1.87.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// Checksum is checksum, identifierString[0..32], 1..1. Spec: "Required. The
	// MD5 checksum over the entire firmware file as a hexadecimal string of
	// length 32."
	Checksum types.IdentifierString32
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 UnpublishFirmwareRequest message. Spec: "This
// contains the field definition of the UnpublishFirmwareRequest PDU sent by the
// CSMS to the Charging Station."
//
// Fields: checksum (identifierString[0..32], 1..1), customData
// ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.87.1
// UnpublishFirmwareRequest.
type Request struct {
	checksum   types.IdentifierString32
	customData *types.CustomDataType
}

// NewRequest returns the UnpublishFirmwareRequest message with the given
// fields. Section 1.87.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		checksum:   fields.Checksum,
		customData: clone.Pointer(fields.CustomData),
	}
}

// Checksum returns checksum (section 1.87.1): "The MD5 checksum over the entire
// firmware file as a hexadecimal string of length 32."
func (r Request) Checksum() types.IdentifierString32 {
	return r.checksum
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
