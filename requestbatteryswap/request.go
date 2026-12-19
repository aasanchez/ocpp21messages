package requestbatteryswap

import (
	"github.com/aasanchez/ocpp21messages/internal/clone"
	types "github.com/aasanchez/ocpp21types"
)

// RequestFields holds the fields of a RequestBatterySwapRequest message
// (section 1.65.1). Build each field with its constructor in ocpp21types. Set
// an optional field to nil to leave it absent.
type RequestFields struct {
	// RequestId is requestId, integer, 1..1. Spec: "Required. Request id to
	// match with BatterySwapRequest."
	RequestId types.Integer
	// IdToken is idToken, [types.IdTokenType], 1..1. Spec: "Required. Id token
	// of EV driver."
	IdToken types.IdTokenType
	// CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it
	// out of the field tables, but "A CustomData element exists as an optional
	// element in the JSON schemas of all types" (Part 2, DataTransfer, section
	// 1).
	CustomData *types.CustomDataType
}

// Request is the OCPP 2.1 RequestBatterySwapRequest message.
//
// Fields: requestId (integer, 1..1), idToken ([types.IdTokenType], 1..1),
// customData ([types.CustomDataType], 0..1).
//
// Spec: OCPP 2.1 Edition 2, Part 2, Messages, section 1.65.1
// RequestBatterySwapRequest.
type Request struct {
	requestId  types.Integer
	idToken    types.IdTokenType
	customData *types.CustomDataType
}

// NewRequest returns the RequestBatterySwapRequest message with the given
// fields. Section 1.65.1 states no rule beyond the rules of the field types,
// which their constructors in ocpp21types check, so NewRequest cannot fail and
// returns no error.
func NewRequest(fields RequestFields) Request {
	return Request{
		requestId:  fields.RequestId,
		idToken:    fields.IdToken,
		customData: clone.Pointer(fields.CustomData),
	}
}

// RequestId returns requestId (section 1.65.1): "Request id to match with
// BatterySwapRequest."
func (r Request) RequestId() types.Integer {
	return r.requestId
}

// IdToken returns idToken (section 1.65.1): "Id token of EV driver."
func (r Request) IdToken() types.IdTokenType {
	return r.idToken
}

// CustomData returns a copy of customData (Part 3, JSON schema), or nil if the
// field is absent.
func (r Request) CustomData() *types.CustomDataType {
	return clone.Pointer(r.customData)
}
