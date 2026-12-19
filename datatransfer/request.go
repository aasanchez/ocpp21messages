package datatransfer

import (
	"encoding/json"

	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a DataTransferRequest message (section
// 1.20.1). Build each field with its constructor in ocpp21types. Set an
// optional field to nil to leave it absent.
type RequestFields struct {
	// MessageId is messageId, string[0..50], 0..1. Spec: "Optional. May be used
	// to indicate a specific message or implementation."
	MessageId *types.String50
	// Data is data, anyType, 0..1. Spec: "Optional. Data without specified
	// length or format. This needs to be decided by both parties (Open to
	// implementation)." Any JSON value, as raw JSON text. nil means that the
	// field is absent. The package does not read it.
	Data json.RawMessage
	// VendorId is vendorId, string[0..255], 1..1. Spec: "Required. This
	// identifies the Vendor specific implementation"
	VendorId types.String255
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 DataTransferRequest message. Spec: "This contains the
// field definition of the DataTransferRequest PDU sent either by the CSMS to
// the Charging Station or vice versa."
//
// Fields: messageId (string[0..50], 0..1), data (anyType, 0..1), vendorId
// (string[0..255], 1..1), customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.20.1
// DataTransferRequest.
type Request struct {
	messageId  *types.String50
	data       json.RawMessage
	vendorId   types.String255
	customData *types.CustomDataType
}

// NewRequest returns the DataTransferRequest message with the given fields.
// Section 1.20.1 states no rule beyond the rules of the field types, which
// their constructors in ocpp21types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		messageId:  clone.Pointer(fields.MessageId),
		data:       clone.Slice(fields.Data),
		vendorId:   fields.VendorId,
		customData: clone.Pointer(fields.CustomData),
	}
}

// MessageId returns a copy of messageId (section 1.20.1), or nil if the field
// is absent: "May be used to indicate a specific message or implementation."
func (r Request) MessageId() *types.String50 {
	return clone.Pointer(r.messageId)
}

// Data returns a copy of data (section 1.20.1): "Data without specified length
// or format. This needs to be decided by both parties (Open to
// implementation)." It returns nil if the field is absent.
func (r Request) Data() json.RawMessage {
	return clone.Slice(r.data)
}

// VendorId returns vendorId (section 1.20.1): "This identifies the Vendor
// specific implementation"
func (r Request) VendorId() types.String255 {
	return r.vendorId
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
